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

type bookUsecase struct {
	repo  domain.BookRepository
	redis *redis.Client
}

func NewBookUsecase(repo domain.BookRepository, rdb *redis.Client) domain.BookUsecase {
	return &bookUsecase{
		repo:  repo,
		redis: rdb,
	}
}

func (u *bookUsecase) invalidateCache(ctx context.Context) {
	iter := u.redis.Scan(ctx, 0, "books:*", 0).Iterator()
	for iter.Next(ctx) {
		u.redis.Del(ctx, iter.Val())
	}
}

func (u *bookUsecase) Create(ctx context.Context, req *domain.BookRequest) (*domain.Book, error) {
	book := &domain.Book{
		Title:       req.Title,
		Description: req.Description,
		AuthorID:    req.AuthorID,
		PublisherID: req.PublisherID,
		PublishedAt: req.PublishedAt,
	}

	err := u.repo.Create(ctx, book)
	if err != nil {
		logger.Log.Error("failed to create book", zap.Error(err))
		return nil, domain.NewAppError(domain.ErrInternal, "failed to create book", err)
	}
	
	u.invalidateCache(ctx)
	foundBook, err := u.repo.FindByID(ctx, book.ID)
	if err != nil {
		return book, nil
	}
	return foundBook, nil
}

type cachedBooks struct {
	Books []*domain.Book `json:"books"`
	Total int64          `json:"total"`
}

func (u *bookUsecase) FindAll(ctx context.Context, filter *domain.BookFilter, pagination *domain.Pagination) ([]*domain.Book, int64, error) {
	cacheKey := fmt.Sprintf("books:page:%d:limit:%d:author:%s:pub:%s:q:%s",
		pagination.GetPage(), pagination.GetLimit(),
		filter.AuthorID.String(), filter.PublisherID.String(), filter.SearchQuery)

	val, err := u.redis.Get(ctx, cacheKey).Result()
	if err == redis.Nil {
		books, total, err := u.repo.FindAll(ctx, filter, pagination)
		if err != nil {
			logger.Log.Error("failed to fetch books from db", zap.Error(err))
			return nil, 0, domain.NewAppError(domain.ErrInternal, "failed to fetch books", err)
		}

		cData := cachedBooks{Books: books, Total: total}
		b, _ := json.Marshal(cData)
		u.redis.Set(ctx, cacheKey, b, 5*time.Minute)

		return books, total, nil
	} else if err != nil {
		logger.Log.Error("redis get error", zap.Error(err))
		return nil, 0, domain.NewAppError(domain.ErrInternal, "cache error", err)
	}

	var cData cachedBooks
	err = json.Unmarshal([]byte(val), &cData)
	if err != nil {
		return nil, 0, domain.NewAppError(domain.ErrInternal, "failed to parse cached data", err)
	}

	return cData.Books, cData.Total, nil
}

func (u *bookUsecase) FindByID(ctx context.Context, id uuid.UUID) (*domain.Book, error) {
	book, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrNotFound, "book not found", err)
	}
	return book, nil
}

func (u *bookUsecase) Update(ctx context.Context, id uuid.UUID, req *domain.BookRequest) (*domain.Book, error) {
	book, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return nil, domain.NewAppError(domain.ErrNotFound, "book not found", err)
	}

	book.Title = req.Title
	book.Description = req.Description
	book.AuthorID = req.AuthorID
	book.PublisherID = req.PublisherID
	book.PublishedAt = req.PublishedAt

	err = u.repo.Update(ctx, book)
	if err != nil {
		logger.Log.Error("failed to update book", zap.Error(err))
		return nil, domain.NewAppError(domain.ErrInternal, "failed to update book", err)
	}
	
	u.invalidateCache(ctx)
	foundBook, _ := u.repo.FindByID(ctx, book.ID)
	if foundBook != nil {
		return foundBook, nil
	}
	return book, nil
}

func (u *bookUsecase) Delete(ctx context.Context, id uuid.UUID) error {
	err := u.repo.Delete(ctx, id)
	if err != nil {
		logger.Log.Error("failed to delete book", zap.Error(err))
		return domain.NewAppError(domain.ErrInternal, "failed to delete book", err)
	}
	
	u.invalidateCache(ctx)
	return nil
}
