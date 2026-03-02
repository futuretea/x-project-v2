package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/futuretea/x-project-v2/server/internal/model"
	"github.com/futuretea/x-project-v2/server/internal/store"
)

// Task represents a task in API responses
type Task struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Completed bool       `json:"completed"`
	Important bool       `json:"important"`
	DueDate   *time.Time `json:"dueDate,omitempty"`
	ListID    string     `json:"listId"`
	CreatedAt time.Time  `json:"createdAt"`
	UpdatedAt time.Time  `json:"updatedAt"`
}

// TaskService provides business logic for tasks
type TaskService struct {
	store *store.Store
}

// NewTaskService creates a new TaskService
func NewTaskService(s *store.Store) *TaskService {
	return &TaskService{store: s}
}

// ListTasks returns all tasks in a list
func (s *TaskService) ListTasks(ctx context.Context, listID string) ([]Task, error) {
	rows, err := s.store.ListTasksByList(ctx, listID)
	if err != nil {
		return nil, err
	}

	tasks := make([]Task, len(rows))
	for i, row := range rows {
		tasks[i] = Task{
			ID:        row.ID,
			Title:     row.Title,
			Completed: row.Completed,
			Important: row.Important,
			DueDate:   row.DueDate,
			ListID:    row.ListID,
			CreatedAt: row.CreatedAt,
			UpdatedAt: row.UpdatedAt,
		}
	}
	return tasks, nil
}

// GetTask returns a single task by ID
func (s *TaskService) GetTask(ctx context.Context, id string) (*Task, error) {
	task, err := s.store.GetTaskByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &Task{
		ID:        task.ID,
		Title:     task.Title,
		Completed: task.Completed,
		Important: task.Important,
		DueDate:   task.DueDate,
		ListID:    task.ListID,
		CreatedAt: task.CreatedAt,
		UpdatedAt: task.UpdatedAt,
	}, nil
}

// CreateTask creates a new task
func (s *TaskService) CreateTask(ctx context.Context, listID, title string, dueDate *time.Time) (*Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, fmt.Errorf("task title cannot be empty")
	}

	task := &model.Task{
		ListID:  listID,
		Title:   title,
		DueDate: dueDate,
	}
	if err := s.store.CreateTask(ctx, task); err != nil {
		return nil, err
	}

	return &Task{
		ID:        task.ID,
		Title:     task.Title,
		Completed: task.Completed,
		Important: task.Important,
		DueDate:   task.DueDate,
		ListID:    task.ListID,
		CreatedAt: task.CreatedAt,
		UpdatedAt: task.UpdatedAt,
	}, nil
}

// UpdateTask updates an existing task
func (s *TaskService) UpdateTask(ctx context.Context, id, title string, dueDate *time.Time) (*Task, error) {
	title = strings.TrimSpace(title)
	if title == "" {
		return nil, fmt.Errorf("task title cannot be empty")
	}

	task, err := s.store.GetTaskByID(ctx, id)
	if err != nil {
		return nil, err
	}

	task.Title = title
	task.DueDate = dueDate
	if err := s.store.UpdateTask(ctx, task); err != nil {
		return nil, err
	}

	return &Task{
		ID:        task.ID,
		Title:     task.Title,
		Completed: task.Completed,
		Important: task.Important,
		DueDate:   task.DueDate,
		ListID:    task.ListID,
		CreatedAt: task.CreatedAt,
		UpdatedAt: task.UpdatedAt,
	}, nil
}

// DeleteTask deletes a task
func (s *TaskService) DeleteTask(ctx context.Context, id string) error {
	return s.store.DeleteTask(ctx, id)
}

// ToggleCompleted toggles the completed status of a task
func (s *TaskService) ToggleCompleted(ctx context.Context, id string) (*Task, error) {
	task, err := s.store.GetTaskByID(ctx, id)
	if err != nil {
		return nil, err
	}

	task.Completed = !task.Completed
	if err := s.store.UpdateTask(ctx, task); err != nil {
		return nil, err
	}

	return &Task{
		ID:        task.ID,
		Title:     task.Title,
		Completed: task.Completed,
		Important: task.Important,
		DueDate:   task.DueDate,
		ListID:    task.ListID,
		CreatedAt: task.CreatedAt,
		UpdatedAt: task.UpdatedAt,
	}, nil
}

// ToggleImportant toggles the important status of a task
func (s *TaskService) ToggleImportant(ctx context.Context, id string) (*Task, error) {
	task, err := s.store.GetTaskByID(ctx, id)
	if err != nil {
		return nil, err
	}

	task.Important = !task.Important
	if err := s.store.UpdateTask(ctx, task); err != nil {
		return nil, err
	}

	return &Task{
		ID:        task.ID,
		Title:     task.Title,
		Completed: task.Completed,
		Important: task.Important,
		DueDate:   task.DueDate,
		ListID:    task.ListID,
		CreatedAt: task.CreatedAt,
		UpdatedAt: task.UpdatedAt,
	}, nil
}
