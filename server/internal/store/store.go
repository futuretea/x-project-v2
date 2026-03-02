package store

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/futuretea/x-project-v2/server/internal/model"
)

var (
	// ErrNotFound is returned when a record is not found
	ErrNotFound = errors.New("record not found")
)

// Store provides data access layer
type Store struct {
	writeDB *gorm.DB
	readDB  *gorm.DB
}

// New creates a new Store instance
func New(writeDB, readDB *gorm.DB) *Store {
	if readDB == nil {
		readDB = writeDB
	}
	return &Store{writeDB: writeDB, readDB: readDB}
}

// --- List Operations ---

// GetListByID retrieves a list by ID
func (s *Store) GetListByID(ctx context.Context, id string) (*model.List, error) {
	var list model.List
	if err := s.readDB.WithContext(ctx).First(&list, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &list, nil
}

// ListLists retrieves all lists ordered by created_at DESC
func (s *Store) ListLists(ctx context.Context) ([]*model.List, error) {
	var lists []*model.List
	err := s.readDB.WithContext(ctx).Order("created_at DESC").Find(&lists).Error
	return lists, err
}

// CreateList creates a new list
func (s *Store) CreateList(ctx context.Context, list *model.List) error {
	return s.writeDB.WithContext(ctx).Create(list).Error
}

// UpdateList updates an existing list
func (s *Store) UpdateList(ctx context.Context, list *model.List) error {
	return s.writeDB.WithContext(ctx).Save(list).Error
}

// DeleteList deletes a list by ID
func (s *Store) DeleteList(ctx context.Context, id string) error {
	return s.writeDB.WithContext(ctx).Delete(&model.List{}, "id = ?", id).Error
}

// CountTasksByList counts tasks in a list
func (s *Store) CountTasksByList(ctx context.Context, listID string) (int64, error) {
	var count int64
	err := s.readDB.WithContext(ctx).Model(&model.Task{}).Where("list_id = ?", listID).Count(&count).Error
	return count, err
}

// --- Task Operations ---

// GetTaskByID retrieves a task by ID
func (s *Store) GetTaskByID(ctx context.Context, id string) (*model.Task, error) {
	var task model.Task
	if err := s.readDB.WithContext(ctx).First(&task, "id = ?", id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &task, nil
}

// ListTasksByList retrieves all tasks in a list
// Order: incomplete first, then important, then by created_at DESC
func (s *Store) ListTasksByList(ctx context.Context, listID string) ([]*model.Task, error) {
	var tasks []*model.Task
	err := s.readDB.WithContext(ctx).
		Where("list_id = ?", listID).
		Order("completed ASC, important DESC, created_at DESC").
		Find(&tasks).Error
	return tasks, err
}

// CreateTask creates a new task
func (s *Store) CreateTask(ctx context.Context, task *model.Task) error {
	return s.writeDB.WithContext(ctx).Create(task).Error
}

// UpdateTask updates an existing task
func (s *Store) UpdateTask(ctx context.Context, task *model.Task) error {
	return s.writeDB.WithContext(ctx).Save(task).Error
}

// DeleteTask deletes a task by ID
func (s *Store) DeleteTask(ctx context.Context, id string) error {
	return s.writeDB.WithContext(ctx).Delete(&model.Task{}, "id = ?", id).Error
}
