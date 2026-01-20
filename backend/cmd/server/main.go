package main

import (
	"fmt"
	"log"
	"os"

	"github.com/labstack/echo/v4"
	"github.com/question-bank/backend/internal/domain"
	"github.com/question-bank/backend/internal/handler"
	"github.com/question-bank/backend/internal/repository"
	"github.com/question-bank/backend/internal/routes"
	"github.com/question-bank/backend/internal/service"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	// Database configuration
	dbHost := getEnv("DB_HOST", "localhost")
	dbPort := getEnv("DB_PORT", "5432")
	dbUser := getEnv("DB_USER", "postgres")
	dbPassword := getEnv("DB_PASSWORD", "postgres")
	dbName := getEnv("DB_NAME", "question_bank")

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable TimeZone=UTC",
		dbHost, dbPort, dbUser, dbPassword, dbName,
	)

	// Connect to database
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Info),
	})
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}

	// Auto-migrate models (for development)
	if err := db.AutoMigrate(
		&domain.Taxonomy{},
		&domain.Question{},
		&domain.QuestionOption{},
	); err != nil {
		log.Fatalf("Failed to migrate database: %v", err)
	}

	// Initialize repositories
	questionRepo := repository.NewQuestionRepository(db)
	taxonomyRepo := repository.NewTaxonomyRepository(db)

	// Initialize services
	questionService := service.NewQuestionService(questionRepo, taxonomyRepo)
	taxonomyService := service.NewTaxonomyService(taxonomyRepo)

	// Initialize handlers
	questionHandler := handler.NewQuestionHandler(questionService)
	taxonomyHandler := handler.NewTaxonomyHandler(taxonomyService)

	// Create Echo instance
	e := echo.New()
	e.HideBanner = true

	// Setup routes
	routes.SetupRoutes(e, questionHandler, taxonomyHandler)

	// Start server
	port := getEnv("PORT", "8080")
	log.Printf("🚀 Question Bank API starting on port %s", port)
	log.Printf("📚 API Documentation: http://localhost:%s/health", port)
	
	if err := e.Start(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
