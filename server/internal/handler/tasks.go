package handler

import (
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/futuretea/x-project-v2/server/internal/store"
)

// ListTasks returns all tasks in a list
func (h *Handler) ListTasks(w http.ResponseWriter, r *http.Request) {
	listID := chi.URLParam(r, "listId")

	tasks, err := h.taskService.ListTasks(r.Context(), listID)
	if err != nil {
		Error(w, http.StatusInternalServerError, "Failed to list tasks")
		return
	}

	JSON(w, http.StatusOK, map[string]interface{}{"tasks": tasks})
}

// GetTask returns a single task
func (h *Handler) GetTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "taskId")

	task, err := h.taskService.GetTask(r.Context(), id)
	if err != nil {
		if err == store.ErrNotFound {
			Error(w, http.StatusNotFound, "Task not found")
			return
		}
		Error(w, http.StatusInternalServerError, "Failed to get task")
		return
	}

	JSON(w, http.StatusOK, task)
}

// CreateTask creates a new task
func (h *Handler) CreateTask(w http.ResponseWriter, r *http.Request) {
	listID := chi.URLParam(r, "listId")

	var req struct {
		Title   string     `json:"title"`
		DueDate *time.Time `json:"dueDate,omitempty"`
	}
	if err := DecodeJSON(r, &req); err != nil {
		Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	task, err := h.taskService.CreateTask(r.Context(), listID, req.Title, req.DueDate)
	if err != nil {
		Error(w, http.StatusBadRequest, err.Error())
		return
	}

	JSON(w, http.StatusCreated, task)
}

// UpdateTask updates an existing task
func (h *Handler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "taskId")

	var req struct {
		Title   string     `json:"title"`
		DueDate *time.Time `json:"dueDate,omitempty"`
	}
	if err := DecodeJSON(r, &req); err != nil {
		Error(w, http.StatusBadRequest, "Invalid request body")
		return
	}

	task, err := h.taskService.UpdateTask(r.Context(), id, req.Title, req.DueDate)
	if err != nil {
		if err == store.ErrNotFound {
			Error(w, http.StatusNotFound, "Task not found")
			return
		}
		Error(w, http.StatusBadRequest, err.Error())
		return
	}

	JSON(w, http.StatusOK, task)
}

// DeleteTask deletes a task
func (h *Handler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "taskId")

	if err := h.taskService.DeleteTask(r.Context(), id); err != nil {
		if err == store.ErrNotFound {
			Error(w, http.StatusNotFound, "Task not found")
			return
		}
		Error(w, http.StatusInternalServerError, "Failed to delete task")
		return
	}

	JSON(w, http.StatusOK, map[string]bool{"success": true})
}

// ToggleTaskCompleted toggles the completed status of a task
func (h *Handler) ToggleTaskCompleted(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "taskId")

	task, err := h.taskService.ToggleCompleted(r.Context(), id)
	if err != nil {
		if err == store.ErrNotFound {
			Error(w, http.StatusNotFound, "Task not found")
			return
		}
		Error(w, http.StatusInternalServerError, "Failed to toggle task")
		return
	}

	JSON(w, http.StatusOK, task)
}

// ToggleTaskImportant toggles the important status of a task
func (h *Handler) ToggleTaskImportant(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "taskId")

	task, err := h.taskService.ToggleImportant(r.Context(), id)
	if err != nil {
		if err == store.ErrNotFound {
			Error(w, http.StatusNotFound, "Task not found")
			return
		}
		Error(w, http.StatusInternalServerError, "Failed to toggle task")
		return
	}

	JSON(w, http.StatusOK, task)
}
