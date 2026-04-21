package repository

import (
	"context"

	"gits-interview/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type bookRepository struct {
	db *gorm.DB
}

func NewBookRepository(db *gorm.DB) domain.BookRepository {
	return &bookRepository{db}
}

func (r *bookRepository) Create(ctx context.Context, book *domain.Book) error {
	return r.db.WithContext(ctx).Create(book).Error
}

func (r *bookRepository) FindAll(ctx context.Context, filter *domain.BookFilter, pagination *domain.Pagination) ([]*domain.Book, int64, error) {
	var books []*domain.Book
	var total int64

	db := r.db.WithContext(ctx).Model(&domain.Book{})

	if filter != nil {
		if filter.AuthorID != uuid.Nil {
			db = db.Where("author_id = ?", filter.AuthorID)
		}
		if filter.PublisherID != uuid.Nil {
			db = db.Where("publisher_id = ?", filter.PublisherID)
		}
		if filter.SearchQuery != "" {
			db = db.Where("title ILIKE ?", "%"+filter.SearchQuery+"%")
		}
	}

	db.Count(&total)

	err := db.Preload("Author").Preload("Publisher").
		Offset(pagination.GetOffset()).Limit(pagination.GetLimit()).
		Order("created_at desc").Find(&books).Error

	return books, total, err
}

func (r *bookRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Book, error) {
	var book domain.Book
	err := r.db.WithContext(ctx).Preload("Author").Preload("Publisher").First(&book, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &book, nil
}

func (r *bookRepository) Update(ctx context.Context, book *domain.Book) error {
	return r.db.WithContext(ctx).Save(book).Error
}

func (r *bookRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&domain.Book{}, "id = ?", id).Error
}
