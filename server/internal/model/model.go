package model

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

// List represents a collection of tasks
type List struct {
	ID        string    `gorm:"primaryKey;type:text" json:"id"`
	Name      string    `gorm:"not null;type:text" json:"name"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`

	Tasks []Task `gorm:"foreignKey:ListID;constraint:OnDelete:CASCADE" json:"-"`
}

// TableName returns the table name for List
func (List) TableName() string {
	return "lists"
}

// BeforeCreate hook to generate UUID
func (l *List) BeforeCreate(_ *gorm.DB) error {
	if l.ID == "" {
		l.ID = uuid.New().String()
	}
	return nil
}

// Task represents a single todo item
type Task struct {
	ID        string     `gorm:"primaryKey;type:text" json:"id"`
	Title     string     `gorm:"not null;type:text" json:"title"`
	Completed bool       `gorm:"default:false" json:"completed"`
	Important bool       `gorm:"default:false" json:"important"`
	DueDate   *time.Time `json:"dueDate,omitempty"`
	ListID    string     `gorm:"not null;type:text;index" json:"listId"`
	CreatedAt time.Time  `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time  `gorm:"autoUpdateTime" json:"updatedAt"`

	List *List `gorm:"foreignKey:ListID" json:"-"`
}

// TableName returns the table name for Task
func (Task) TableName() string {
	return "tasks"
}

// BeforeCreate hook to generate UUID
func (t *Task) BeforeCreate(_ *gorm.DB) error {
	if t.ID == "" {
		t.ID = uuid.New().String()
	}
	return nil
}

// AllModels returns all models for migration
func AllModels() []interface{} {
	return []interface{}{
		&List{},
		&Task{},
	}
}
