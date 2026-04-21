package repository

import (
	"context"

	"gits-interview/internal/domain"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type publisherRepository struct {
	db *gorm.DB
}

func NewPublisherRepository(db *gorm.DB) domain.PublisherRepository {
	return &publisherRepository{db}
}

func (r *publisherRepository) Create(ctx context.Context, publisher *domain.Publisher) error {
	return r.db.WithContext(ctx).Create(publisher).Error
}

func (r *publisherRepository) FindAll(ctx context.Context, pagination *domain.Pagination) ([]*domain.Publisher, int64, error) {
	var publishers []*domain.Publisher
	var total int64

	db := r.db.WithContext(ctx).Model(&domain.Publisher{})
	db.Count(&total)

	err := db.Offset(pagination.GetOffset()).Limit(pagination.GetLimit()).Order("created_at desc").Find(&publishers).Error
	return publishers, total, err
}

func (r *publisherRepository) FindByID(ctx context.Context, id uuid.UUID) (*domain.Publisher, error) {
	var pub domain.Publisher
	err := r.db.WithContext(ctx).First(&pub, "id = ?", id).Error
	if err != nil {
		return nil, err
	}
	return &pub, nil
}

func (r *publisherRepository) Update(ctx context.Context, publisher *domain.Publisher) error {
	return r.db.WithContext(ctx).Save(publisher).Error
}

func (r *publisherRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&domain.Publisher{}, "id = ?", id).Error
}
