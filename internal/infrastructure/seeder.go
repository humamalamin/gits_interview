package infrastructure

import (
	"time"

	"gits-interview/internal/domain"
	"gits-interview/pkg/logger"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

func SeedIfEmpty(db *gorm.DB) {
	var count int64
	db.Model(&domain.User{}).Count(&count)

	if count > 0 {
		// Database already seeded or has data
		return
	}

	logger.Log.Info("Seeding example data into the database...")

	// 1. Seed User
	hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
	user := domain.User{
		Email:    "admin@example.com",
		Password: string(hashedPassword),
	}
	if err := db.Create(&user).Error; err != nil {
		logger.Log.Error("failed to seed user", zap.Error(err))
	}

	// 2. Seed Authors
	authors := []domain.Author{
		{Name: "J.K. Rowling", Bio: "British author, best known for the Harry Potter series."},
		{Name: "George R.R. Martin", Bio: "American novelist and short story writer, best known for A Song of Ice and Fire."},
	}
	if err := db.Create(&authors).Error; err != nil {
		logger.Log.Error("failed to seed authors", zap.Error(err))
	}

	// 3. Seed Publishers
	publishers := []domain.Publisher{
		{Name: "Bloomsbury Publishing", Address: "Bedford Square, London"},
		{Name: "Bantam Books", Address: "New York City, NY"},
	}
	if err := db.Create(&publishers).Error; err != nil {
		logger.Log.Error("failed to seed publishers", zap.Error(err))
	}

	// 4. Seed Books
	books := []domain.Book{
		{
			Title:       "Harry Potter and the Philosopher's Stone",
			Description: "A young wizard discovers his magical heritage.",
			AuthorID:    authors[0].ID,
			PublisherID: publishers[0].ID,
			PublishedAt: time.Date(1997, 6, 26, 0, 0, 0, 0, time.UTC),
		},
		{
			Title:       "Harry Potter and the Chamber of Secrets",
			Description: "Harry's second year at Hogwarts.",
			AuthorID:    authors[0].ID,
			PublisherID: publishers[0].ID,
			PublishedAt: time.Date(1998, 7, 2, 0, 0, 0, 0, time.UTC),
		},
		{
			Title:       "A Game of Thrones",
			Description: "Noble families vie for control of the Iron Throne.",
			AuthorID:    authors[1].ID,
			PublisherID: publishers[1].ID,
			PublishedAt: time.Date(1996, 8, 1, 0, 0, 0, 0, time.UTC),
		},
		{
			Title:       "A Clash of Kings",
			Description: "The Seven Kingdoms enter a bitter civil war.",
			AuthorID:    authors[1].ID,
			PublisherID: publishers[1].ID,
			PublishedAt: time.Date(1998, 11, 16, 0, 0, 0, 0, time.UTC),
		},
	}
	if err := db.Create(&books).Error; err != nil {
		logger.Log.Error("failed to seed books", zap.Error(err))
	}

	logger.Log.Info("Database successfully seeded with example data!")
}
