package main

import (
	"gits-interview/internal/config"
	"gits-interview/internal/handler"
	"gits-interview/internal/infrastructure"
	"gits-interview/internal/middleware"
	"gits-interview/internal/repository"
	"gits-interview/internal/usecase"
	"gits-interview/pkg/logger"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"

	_ "gits-interview/docs" // Ignore if this throws an error before swag init
)

// @title           Go REST API
// @version         1.0
// @description     This is a sample REST API for the interview project.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /api/v1

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
func main() {
	// Initialize logger
	logger.InitLogger()
	defer logger.Sync()

	// Load config
	cfg := config.LoadConfig()

	// Initialize DB & Redis
	db := infrastructure.NewDatabase(cfg)
	infrastructure.SeedIfEmpty(db)
	redisClient := infrastructure.NewRedisClient(cfg)

	// Initialize JWT Service
	jwtService := infrastructure.NewJWTService(cfg)

	// Repositories
	userRepo := repository.NewUserRepository(db)
	authorRepo := repository.NewAuthorRepository(db)
	publisherRepo := repository.NewPublisherRepository(db)
	bookRepo := repository.NewBookRepository(db)

	// Usecases
	userUsecase := usecase.NewUserUsecase(userRepo, jwtService)
	authorUsecase := usecase.NewAuthorUsecase(authorRepo, redisClient)
	publisherUsecase := usecase.NewPublisherUsecase(publisherRepo)
	bookUsecase := usecase.NewBookUsecase(bookRepo, redisClient)

	// Gin Engine
	r := gin.New()

	// Global Middlewares
	r.Use(middleware.Logger())
	r.Use(gin.Recovery())

	// API Group V1
	v1 := r.Group("/api/v1")

	// Auth Routes
	handler.NewAuthHandler(v1, userUsecase)

	// Protected Routes
	protected := v1.Group("")
	protected.Use(middleware.JWTAuth(jwtService))

	handler.NewAuthorHandler(protected, authorUsecase)
	handler.NewPublisherHandler(protected, publisherUsecase)
	handler.NewBookHandler(protected, bookUsecase)

	// Swagger Endpoint
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Start Server
	port := cfg.AppPort
	if port == "" {
		port = "8080"
	}
	
	logger.Log.Info("Server starting", zap.String("port", port))
	if err := r.Run(":" + port); err != nil {
		logger.Log.Fatal("Failed to start server", zap.Error(err))
	}
}
