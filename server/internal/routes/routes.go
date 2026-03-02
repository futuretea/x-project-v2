package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

// Route represents a single route
type Route struct {
	Method  string
	Pattern string
	Handler http.HandlerFunc
	Meta    Meta
}

// Meta contains metadata about a route
type Meta struct {
	Group       string
	Description string
}

// Registry holds all registered routes
type Registry struct {
	routes []Route
	prefix string
}

// GetRegistry creates a new Registry
func GetRegistry() *Registry {
	return &Registry{routes: make([]Route, 0)}
}

// WithPrefix creates a new Registry with a prefix
func (r *Registry) WithPrefix(prefix string) *Registry {
	return &Registry{routes: r.routes, prefix: prefix}
}

// Register adds a route to the registry and registers it with the router
func (r *Registry) Register(router chi.Router, route Route) {
	route.Pattern = r.prefix + route.Pattern
	r.routes = append(r.routes, route)

	registerMethods := map[string]func(string, http.HandlerFunc){
		"GET":    router.Get,
		"POST":   router.Post,
		"PUT":    router.Put,
		"DELETE": router.Delete,
		"PATCH":  router.Patch,
	}

	if register, ok := registerMethods[route.Method]; ok {
		register(route.Pattern, route.Handler)
	}
}

// GetRoutes returns all registered routes
func (r *Registry) GetRoutes() []Route {
	return r.routes
}
