package routes

import (
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/question-bank/backend/internal/handler"
)

// SetupRoutes configures all API routes
func SetupRoutes(e *echo.Echo, qh *handler.QuestionHandler, th *handler.TaxonomyHandler) {
	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"http://localhost:3000", "http://localhost:3001"},
		AllowMethods: []string{echo.GET, echo.POST, echo.PUT, echo.DELETE, echo.OPTIONS},
		AllowHeaders: []string{echo.HeaderOrigin, echo.HeaderContentType, echo.HeaderAccept, echo.HeaderAuthorization},
	}))

	// Health check
	e.GET("/health", func(c echo.Context) error {
		return c.JSON(200, map[string]string{
			"status":  "healthy",
			"service": "question-bank-api",
		})
	})

	// API v1 group
	api := e.Group("/api/v1")

	// Questions routes
	questions := api.Group("/questions")
	questions.POST("", qh.CreateQuestion)
	questions.GET("", qh.ListQuestions)
	questions.GET("/:id", qh.GetQuestion)
	questions.PUT("/:id", qh.UpdateQuestion)
	questions.DELETE("/:id", qh.DeleteQuestion)

	// Taxonomies routes
	taxonomies := api.Group("/taxonomies")
	taxonomies.POST("", th.CreateTaxonomy)
	taxonomies.GET("", th.ListTaxonomies)
	taxonomies.GET("/tree", th.GetTaxonomyTree)
	taxonomies.GET("/:id", th.GetTaxonomy)
	taxonomies.PUT("/:id", th.UpdateTaxonomy)
	taxonomies.DELETE("/:id", th.DeleteTaxonomy)

	// Exam generation
	api.POST("/exams/generate", qh.GenerateExam)
}
