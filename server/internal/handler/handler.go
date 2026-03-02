package handler

import (
	"encoding/json"
	"net/http"

	"github.com/futuretea/x-project-v2/server/internal/config"
	"github.com/futuretea/x-project-v2/server/internal/service"
	"github.com/futuretea/x-project-v2/server/internal/store"
)

// Handler holds all HTTP handlers
type Handler struct {
	store       *store.Store
	config      *config.Config
	listService *service.ListService
	taskService *service.TaskService
}

// New creates a new Handler
func New(s *store.Store, cfg *config.Config, ls *service.ListService, ts *service.TaskService) *Handler {
	return &Handler{
		store:       s,
		config:      cfg,
		listService: ls,
		taskService: ts,
	}
}

// JSON writes a JSON response
func JSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(data)
}

// Error writes an error response
func Error(w http.ResponseWriter, status int, message string) {
	JSON(w, status, map[string]string{"error": message})
}

// DecodeJSON decodes a JSON request body
func DecodeJSON(r *http.Request, v interface{}) error {
	return json.NewDecoder(r.Body).Decode(v)
}
