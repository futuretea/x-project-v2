package handler

import (
	"net/http"

	"github.com/futuretea/x-project-v2/server/internal/version"
)

// Health returns the health status of the server
func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	JSON(w, http.StatusOK, map[string]interface{}{
		"status":  "ok",
		"version": version.Get(),
	})
}
