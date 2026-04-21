package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Book struct {
	ID          uuid.UUID      `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	Title       string         `gorm:"not null" json:"title"`
	Description string         `gorm:"type:text" json:"description"`
	AuthorID    uuid.UUID      `gorm:"type:uuid;not null" json:"author_id"`
	PublisherID uuid.UUID      `gorm:"type:uuid;not null" json:"publisher_id"`
	PublishedAt time.Time      `json:"published_at"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`

	Author    *Author    `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	Publisher *Publisher `gorm:"foreignKey:PublisherID" json:"publisher,omitempty"`
}

type BookRequest struct {
	Title       string    `json:"title" binding:"required"`
	Description string    `json:"description"`
	AuthorID    uuid.UUID `json:"author_id" binding:"required"`
	PublisherID uuid.UUID `json:"publisher_id" binding:"required"`
	PublishedAt time.Time `json:"published_at" binding:"required"`
}

// BookFilter helps in abstracting filter parameters for books.
type BookFilter struct {
	AuthorID    uuid.UUID
	PublisherID uuid.UUID
	SearchQuery string
}

type BookRepository interface {
	Create(ctx context.Context, book *Book) error
	FindAll(ctx context.Context, filter *BookFilter, pagination *Pagination) ([]*Book, int64, error)
	FindByID(ctx context.Context, id uuid.UUID) (*Book, error)
	Update(ctx context.Context, book *Book) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type BookUsecase interface {
	Create(ctx context.Context, req *BookRequest) (*Book, error)
	FindAll(ctx context.Context, filter *BookFilter, pagination *Pagination) ([]*Book, int64, error)
	FindByID(ctx context.Context, id uuid.UUID) (*Book, error)
	Update(ctx context.Context, id uuid.UUID, req *BookRequest) (*Book, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
