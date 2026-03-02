package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/futuretea/x-project-v2/server/internal/model"
	"github.com/futuretea/x-project-v2/server/internal/store"
)

// List represents a list in API responses
type List struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// ListService provides business logic for lists
type ListService struct {
	store *store.Store
}

// NewListService creates a new ListService
func NewListService(s *store.Store) *ListService {
	return &ListService{store: s}
}

// ListLists returns all lists
func (s *ListService) ListLists(ctx context.Context) ([]List, error) {
	rows, err := s.store.ListLists(ctx)
	if err != nil {
		return nil, err
	}

	lists := make([]List, len(rows))
	for i, row := range rows {
		lists[i] = List{
			ID:        row.ID,
			Name:      row.Name,
			CreatedAt: row.CreatedAt,
			UpdatedAt: row.UpdatedAt,
		}
	}
	return lists, nil
}

// GetList returns a single list by ID
func (s *ListService) GetList(ctx context.Context, id string) (*List, error) {
	list, err := s.store.GetListByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return &List{
		ID:        list.ID,
		Name:      list.Name,
		CreatedAt: list.CreatedAt,
		UpdatedAt: list.UpdatedAt,
	}, nil
}

// CreateList creates a new list
func (s *ListService) CreateList(ctx context.Context, name string) (*List, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("list name cannot be empty")
	}

	list := &model.List{Name: name}
	if err := s.store.CreateList(ctx, list); err != nil {
		return nil, err
	}

	return &List{
		ID:        list.ID,
		Name:      list.Name,
		CreatedAt: list.CreatedAt,
		UpdatedAt: list.UpdatedAt,
	}, nil
}

// UpdateList updates an existing list
func (s *ListService) UpdateList(ctx context.Context, id, name string) (*List, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("list name cannot be empty")
	}

	list, err := s.store.GetListByID(ctx, id)
	if err != nil {
		return nil, err
	}

	list.Name = name
	if err := s.store.UpdateList(ctx, list); err != nil {
		return nil, err
	}

	return &List{
		ID:        list.ID,
		Name:      list.Name,
		CreatedAt: list.CreatedAt,
		UpdatedAt: list.UpdatedAt,
	}, nil
}

// DeleteList deletes a list
func (s *ListService) DeleteList(ctx context.Context, id string) error {
	// Check if list has tasks
	count, err := s.store.CountTasksByList(ctx, id)
	if err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("cannot delete list with tasks")
	}

	return s.store.DeleteList(ctx, id)
}
