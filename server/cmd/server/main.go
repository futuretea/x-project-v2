package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/futuretea/x-project-v2/server/internal/config"
	"github.com/futuretea/x-project-v2/server/internal/database"
	"github.com/futuretea/x-project-v2/server/internal/handler"
	"github.com/futuretea/x-project-v2/server/internal/middleware"
	"github.com/futuretea/x-project-v2/server/internal/routes"
	"github.com/futuretea/x-project-v2/server/internal/service"
	"github.com/futuretea/x-project-v2/server/internal/store"
	"github.com/futuretea/x-project-v2/server/internal/version"
)

func main() {
	redirectLogs()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load configuration: %v", err)
	}

	log.Printf("x-project-v2 Server version %s", version.Get())

	db, err := database.New(cfg)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer closeDatabase(db)

	if err := db.Migrate(); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	s := store.New(db.DB, db.ReadDB)
	listService := service.NewListService(s)
	taskService := service.NewTaskService(s)
	h := handler.New(s, cfg, listService, taskService)

	r := setupRouter(cfg, h)
	srv := &http.Server{Addr: fmt.Sprintf(":%d", cfg.Port), Handler: r}

	go func() {
		log.Printf("Server starting on port %d", cfg.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	if cfg.StdinKeepalive {
		go monitorStdin(quit)
	}

	<-quit

	// Hard deadline: if graceful shutdown takes longer than 10s, force exit.
	go func() {
		time.Sleep(10 * time.Second)
		log.Println("Graceful shutdown timed out, forcing exit")
		os.Exit(1)
	}()

	log.Println("Shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := srv.Shutdown(ctx); err != nil {
		log.Fatalf("Server forced to shutdown: %v", err)
	}

	log.Println("Server stopped")
}

func redirectLogs() {
	logFile := os.Getenv("LOG_FILE")
	if logFile == "" {
		return
	}
	f, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
	if err != nil {
		return
	}
	defer f.Close()
	os.Stdout = f
	os.Stderr = f
	log.SetOutput(f)
}

func closeDatabase(db *database.Database) {
	if err := db.Close(); err != nil {
		log.Printf("Failed to close database: %v", err)
	}
}

func setupRouter(cfg *config.Config, h *handler.Handler) *chi.Mux {
	r := chi.NewRouter()

	r.Use(chimiddleware.RequestID)
	r.Use(chimiddleware.RealIP)
	r.Use(middleware.SanitizedLogger)
	r.Use(chimiddleware.Recoverer)

	if len(cfg.CORSOrigins) > 0 {
		r.Use(cors.Handler(cors.Options{
			AllowedOrigins:   cfg.CORSOrigins,
			AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "PATCH", "OPTIONS"},
			AllowedHeaders:   []string{"Accept", "Content-Type", "Authorization"},
			AllowCredentials: true,
			MaxAge:           300,
		}))
	}

	r.Use(middleware.TauriAuth(cfg))

	reg := routes.GetRegistry()
	reg.Register(r, routes.Route{
		Method:  "GET",
		Pattern: "/health",
		Handler: h.Health,
		Meta:    routes.Meta{Group: "Health", Description: "Health check"},
	})

	apiReg := reg.WithPrefix("/api")
	apiReg.Register(r, routes.Route{Method: "GET", Pattern: "/lists", Handler: h.ListLists, Meta: routes.Meta{Group: "Lists", Description: "List all lists"}})
	apiReg.Register(r, routes.Route{Method: "POST", Pattern: "/lists", Handler: h.CreateList, Meta: routes.Meta{Group: "Lists", Description: "Create list"}})
	apiReg.Register(r, routes.Route{Method: "GET", Pattern: "/lists/{listId}", Handler: h.GetList, Meta: routes.Meta{Group: "Lists", Description: "Get list"}})
	apiReg.Register(r, routes.Route{Method: "PUT", Pattern: "/lists/{listId}", Handler: h.UpdateList, Meta: routes.Meta{Group: "Lists", Description: "Update list"}})
	apiReg.Register(r, routes.Route{Method: "DELETE", Pattern: "/lists/{listId}", Handler: h.DeleteList, Meta: routes.Meta{Group: "Lists", Description: "Delete list"}})
	apiReg.Register(r, routes.Route{Method: "GET", Pattern: "/lists/{listId}/tasks", Handler: h.ListTasks, Meta: routes.Meta{Group: "Tasks", Description: "List tasks"}})
	apiReg.Register(r, routes.Route{Method: "POST", Pattern: "/lists/{listId}/tasks", Handler: h.CreateTask, Meta: routes.Meta{Group: "Tasks", Description: "Create task"}})
	apiReg.Register(r, routes.Route{Method: "GET", Pattern: "/tasks/{taskId}", Handler: h.GetTask, Meta: routes.Meta{Group: "Tasks", Description: "Get task"}})
	apiReg.Register(r, routes.Route{Method: "PUT", Pattern: "/tasks/{taskId}", Handler: h.UpdateTask, Meta: routes.Meta{Group: "Tasks", Description: "Update task"}})
	apiReg.Register(r, routes.Route{Method: "DELETE", Pattern: "/tasks/{taskId}", Handler: h.DeleteTask, Meta: routes.Meta{Group: "Tasks", Description: "Delete task"}})
	apiReg.Register(r, routes.Route{Method: "POST", Pattern: "/tasks/{taskId}/toggle-completed", Handler: h.ToggleTaskCompleted, Meta: routes.Meta{Group: "Tasks", Description: "Toggle completed"}})
	apiReg.Register(r, routes.Route{Method: "POST", Pattern: "/tasks/{taskId}/toggle-important", Handler: h.ToggleTaskImportant, Meta: routes.Meta{Group: "Tasks", Description: "Toggle important"}})

	r.Get("/*", func(w http.ResponseWriter, r *http.Request) {
		http.FileServer(http.Dir(cfg.StaticDir)).ServeHTTP(w, r)
	})

	return r
}

func monitorStdin(quit chan<- os.Signal) {
	buf := make([]byte, 1)
	for {
		if _, err := os.Stdin.Read(buf); err != nil {
			log.Println("Stdin closed, shutting down (parent process died)")
			quit <- syscall.SIGTERM
			return
		}
	}
}
