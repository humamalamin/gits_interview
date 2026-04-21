package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"gits-interview/internal/domain"
	"gits-interview/pkg/logger"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type authorUsecase struct {
	repo  domain.AuthorRepository
	redis *redis.Client
}

func NewAuthorUsecase(repo domain.AuthorRepository, rdb *redis.Client) domain.AuthorUsecase {
	return &authorUsecase{
		repo:  repo,
		redis: rdb,
	}
}

func (u *authorUsecase) invalidateCache(ctx context.Context) {
	iter := u.redis.Scan(ctx, 0, "authors:*", 0).Iterator()
	for iter.Next(ctx) {
		u.redis.Del(ctx, iter.Val())
	}
}

func (u *authorUsecase) Create(ctx context.Context, req *domain.AuthorRequest) (*domain.Author, error) {
	author := &domain.Author{
		Name: req.Name,
		Bio:  req.Bio,
	}

	err := u.repo.Create(ctx, author)
	if err != nil {
		logger.Log.Error("failed to create author", zap.Error(err))
		return nil, domain.NewAppError(domain.ErrInternal, "failed to create author", err)
	}
	
	u.invalidateCache(ctx)
	return author, nil
}

type cachedAuthors struct {
	Authors []*domain.Author `json:"authors"`
	Total   int64            `json:"total"`
}

func (u *authorUsecase) FindAll(ctx context.Context, pagination *domain.Pagination) ([]*domain.Author, int64, error) {
	cacheKey := fmt.Sprintf("authors:page:%d:limit:%d", pagination.GetPage(), pagination.GetLimit())
	
	val, err := u.redis.Get(ctx, cacheKey).Result()
	if err == redis.Nil {
		authors, total, err := u.repo.FindAll(ctx, pagination)
		if err != nil {
			logger.Log.Error("failed to fetch authors from db", zap.Error(err))
			return nil, 0, domain.NewAppError(domain.ErrInternal, "failed to fetch authors", err)
		}

		cData := cachedAuthors{Authors: authors, Total: total}
		b, _ := json.Marshal(cData)
		u.redis.Set(ctx, cacheKey, b, 5*time.Minute)

		return authors, total, nil
	} else if err != nil {
		logger.Log.Error("redis get error", zap.Error(err))
		return nil, 0, domain.NewAppError(domain.ErrInternal, "cache error", err)
	}

	var cData cachedAuthors
	err = json.Unmarshal([]byte(val), &cData)
	if err != nil {
		return nil, 0, domain.NewAppError(domain.ErrInternal, "failed to parse cached data", err)
	}

	return cData.Authors, cData.Total, nil
}

func (u *authorUsecase) FindByID(ctx context.Context, id uuid.UUID) (*domain.Author, error) {
	author, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrNotFound, "author not found", err)
	}
	return author, nil
}

func (u *authorUsecase) Update(ctx context.Context, id uuid.UUID, req *domain.AuthorRequest) (*domain.Author, error) {
	author, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrNotFound, "author not found", err)
	}

	author.Name = req.Name
	author.Bio = req.Bio

	err = u.repo.Update(ctx, author)
	if err != nil {
		logger.Log.Error("failed to update author", zap.Error(err))
		return nil, domain.NewAppError(domain.ErrInternal, "failed to update author", err)
	}
	
	u.invalidateCache(ctx)
	return author, nil
}

func (u *authorUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	err := u.repo.Delete(ctx, id)
	if err != nil {
		logger.Log.Error("failed to delete author", zap.Error(err))
		return domain.NewAppError(domain.ErrInternal, "failed to delete author", err)
	}

	u.invalidateCache(ctx)
	return nil
}
