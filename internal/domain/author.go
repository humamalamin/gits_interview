package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Author struct {
	ID        uuid.UUID      `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	Name      string         `gorm:"not null" json:"name"`
	Bio       string         `gorm:"type:text" json:"bio"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

type AuthorRequest struct {
	Name string `json:"name" binding:"required"`
	Bio  string `json:"bio"`
}

type AuthorRepository interface {
	Create(ctx context.Context, author *Author) error
	FindAll(ctx context.Context, pagination *Pagination) ([]*Author, int64, error)
	FindByID(ctx context.Context, id uuid.UUID) (*Author, error)
	Update(ctx context.Context, author *Author) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type AuthorUsecase interface {
	Create(ctx context.Context, req *AuthorRequest) (*Author, error)
	FindAll(ctx context.Context, pagination *Pagination) ([]*Author, int64, error)
	FindByID(ctx context.Context, id uuid.UUID) (*Author, error)
	Update(ctx context.Context, id uuid.UUID, req *AuthorRequest) (*Author, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
