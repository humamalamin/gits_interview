package repository

import (
	"context"

	"gits-interview/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type authorRepository struct {
	db *gorm.DB
}

func NewAuthorRepository(db *gorm.DB) domain.AuthorRepository {
	return &authorRepository{db}
}

func (r *authorRepository) Create(ctx context.Context, author *domain.Author) error {
	return r.db.WithContext(ctx).Create(author).Error
}

func (r *authorRepository) FindAll(ctx context.Context, pagination *domain.Pagination) ([]*domain.Author, int64, error) {
	var authors []*domain.Author
	var total int64

	db := r.db.WithContext(ctx).Model(&domain.Author{})
	db.Count(&total)

	offset := pagination.GetOffset()
	err := db.Offset(offset).Limit(pagination.GetLimit()).Order("created_at desc").Find(&authors).Error
	return authors, total, err
}

func (r *authorRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Author, error) {
	var author domain.Author
	err := r.db.WithContext(ctx).First(&author, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &author, nil
}

func (r *authorRepository) Update(ctx context.Context, author *domain.Author) error {
	return r.db.WithContext(ctx).Save(author).Error
}

func (r *authorRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&domain.Author{}, "id = ?", id).Error
}
