package usecase

import (
	"context"

	"gits-interview/internal/domain"
	"gits-interview/pkg/logger"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type publisherUsecase struct {
	repo domain.PublisherRepository
}

func NewPublisherUsecase(repo domain.PublisherRepository) domain.PublisherUsecase {
	return &publisherUsecase{
		repo: repo,
	}
}

func (u *publisherUsecase) Create(ctx context.Context, req *domain.PublisherRequest) (*domain.Publisher, error) {
	publisher := &domain.Publisher{
		Name:    req.Name,
		Address: req.Address,
	}

	err := u.repo.Create(ctx, publisher)
	if err != nil {
		logger.Log.Error("failed to create publisher", zap.Error(err))
		return nil, domain.NewAppError(domain.ErrInternal, "failed to create publisher", err)
	}
	return publisher, nil
}

func (u *publisherUsecase) FindAll(ctx context.Context, pagination *domain.Pagination) ([]*domain.Publisher, int64, error) {
	pubs, total, err := u.repo.FindAll(ctx, pagination)
	if err != nil {
		logger.Log.Error("failed to fetch publishers", zap.Error(err))
		return nil, 0, domain.NewAppError(domain.ErrInternal, "failed to fetch publishers", err)
	}
	return pubs, total, nil
}

func (u *publisherUsecase) FindByID(ctx context.Context, id uuid.UUID) (*domain.Publisher, error) {
	pub, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrNotFound, "publisher not found", err)
	}
	return pub, nil
}

func (u *publisherUsecase) Update(ctx context.Context, id uuid.UUID, req *domain.PublisherRequest) (*domain.Publisher, error) {
	publisher, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrNotFound, "publisher not found", err)
	}

	publisher.Name = req.Name
	publisher.Address = req.Address

	err = u.repo.Update(ctx, publisher)
	if err != nil {
		logger.Log.Error("failed to update publisher", zap.Error(err))
		return nil, domain.NewAppError(domain.ErrInternal, "failed to update publisher", err)
	}
	return publisher, nil
}

func (u *publisherUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	err := u.repo.Delete(ctx, id)
	if err != nil {
		logger.Log.Error("failed to delete publisher", zap.Error(err))
		return domain.NewAppError(domain.ErrInternal, "failed to delete publisher", err)
	}
	return nil
}
