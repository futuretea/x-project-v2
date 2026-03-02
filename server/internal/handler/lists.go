package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/futuretea/x-project-v2/server/internal/store"
)

// ListLists returns all lists
func (h *Handler) ListLists(w http.ResponseWriter, r *http.Request) {
	lists, err := h.listService.ListLists(r.Context())
	if err != nil {
		Error(w, http.StatusInternalServerError, "Failed to list lists")
		return
	}
	JSON(w, http.StatusOK, map[string]interface{}{"lists": lists})
}

// GetList returns a single list
func (h *Handler) GetList(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "listId")

	list, err := h.listService.GetList(r.Context(), id)
	if err != nil {
		if err == store.ErrNotFound {
			Error(w, http.StatusNotFound, "List not found")
			return
		}
		Error(w, http.StatusInternalServerError, "Failed to get list")
		return
	}

	JSON(w, http.StatusOK, list)
}

// CreateList creates a new list
func (h *Handler) CreateList(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name string `json:"name"`
	}
	if err := DecodeJSON(r, &req); err != nil {
		Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	list, err := h.listService.CreateList(r.Context(), req.Name)
	if err != nil {
		Error(w, http.StatusBadRequest, err.Error())
		return
	}

	JSON(w, http.StatusCreated, list)
}

// UpdateList updates an existing list
func (h *Handler) UpdateList(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "listId")

	var req struct {
		Name string `json:"name"`
	}
	if err := DecodeJSON(r, &req); err != nil {
		Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	list, err := h.listService.UpdateList(r.Context(), id, req.Name)
	if err != nil {
		if err == store.ErrNotFound {
			Error(w, http.StatusNotFound, "List not found")
			return
		}
		Error(w, http.StatusBadRequest, err.Error())
		return
	}

	JSON(w, http.StatusOK, list)
}

// DeleteList deletes a list
func (h *Handler) DeleteList(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "listId")

	if err := h.listService.DeleteList(r.Context(), id); err != nil {
		if err == store.ErrNotFound {
			Error(w, http.StatusNotFound, "List not found")
			return
		}
		Error(w, http.StatusBadRequest, err.Error())
		return
	}

	JSON(w, http.StatusOK, map[string]bool{"success": true})
}
