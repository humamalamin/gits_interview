package infrastructure

import (
	"fmt"

	"gits-interview/internal/config"
	"gits-interview/internal/domain"
	"gits-interview/pkg/logger"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"go.uber.org/zap"
)

func NewDatabase(cfg *config.Config) *gorm.DB {
	dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=UTC",
		cfg.DBHost,
		cfg.DBUser,
		cfg.DBPassword,
		cfg.DBName,
		cfg.DBPort,
	)

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		logger.Log.Fatal("Failed to connect to database", zap.Error(err))
	}

	// Create UUID extension before migrating
	db.Exec("CREATE EXTENSION IF NOT EXISTS \"uuid-ossp\";")

	// Auto-migrate tables
	err = db.AutoMigrate(
		&domain.User{},
		&domain.Author{},
		&domain.Publisher{},
		&domain.Book{},
	)
	if err != nil {
		logger.Log.Fatal("Failed to auto-migrate database", zap.Error(err))
	}

	logger.Log.Info("Database connection established")
	return db
}
