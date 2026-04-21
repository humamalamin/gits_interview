package domain

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Publisher struct {
	ID        uuid.UUID      `gorm:"type:uuid;primary_key;default:uuid_generate_v4()" json:"id"`
	Name      string         `gorm:"not null" json:"name"`
	Address   string         `gorm:"type:text" json:"address"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"deleted_at,omitempty"`
}

type PublisherRequest struct {
	Name    string `json:"name" binding:"required"`
	Address string `json:"address"`
}

type PublisherRepository interface {
	Create(ctx context.Context, publisher *Publisher) error
	FindAll(ctx context.Context, pagination *Pagination) ([]*Publisher, int64, error)
	FindByID(ctx context.Context, id uuid.UUID) (*Publisher, error)
	Update(ctx context.Context, publisher *Publisher) error
	Delete(ctx context.Context, id uuid.UUID) error
}

type PublisherUsecase interface {
	Create(ctx context.Context, req *PublisherRequest) (*Publisher, error)
	FindAll(ctx context.Context, pagination *Pagination) ([]*Publisher, int64, error)
	FindByID(ctx context.Context, id uuid.UUID) (*Publisher, error)
	Update(ctx context.Context, id uuid.UUID, req *PublisherRequest) (*Publisher, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
