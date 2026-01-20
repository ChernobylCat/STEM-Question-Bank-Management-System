package handler

import (
	"net/http"
	"strconv"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/question-bank/backend/internal/dto"
	"github.com/question-bank/backend/internal/service"
)

// QuestionHandler handles HTTP requests for questions
type QuestionHandler struct {
	service *service.QuestionService
}

// NewQuestionHandler creates a new QuestionHandler
func NewQuestionHandler(service *service.QuestionService) *QuestionHandler {
	return &QuestionHandler{service: service}
}

// CreateQuestion handles POST /api/v1/questions
// @Summary Create a new question
// @Description Create a new question with optional options and taxonomy associations
// @Tags Questions
// @Accept json
// @Produce json
// @Param request body dto.CreateQuestionRequest true "Question data"
// @Success 201 {object} dto.QuestionResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/questions [post]
func (h *QuestionHandler) CreateQuestion(c echo.Context) error {
	var req dto.CreateQuestionRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body: " + err.Error(),
			Code:    http.StatusBadRequest,
		})
	}

	// Basic validation
	if req.Title == "" {
		return echo.NewHTTPError(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: "Title is required",
			Code:    http.StatusBadRequest,
		})
	}
	if len(req.Content.Blocks) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: "Content blocks are required",
			Code:    http.StatusBadRequest,
		})
	}

	question, err := h.service.Create(c.Request().Context(), &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "internal_error",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
	}

	return c.JSON(http.StatusCreated, question)
}

// GetQuestion handles GET /api/v1/questions/:id
// @Summary Get a question by ID
// @Description Retrieve a question with its options and taxonomies
// @Tags Questions
// @Produce json
// @Param id path string true "Question ID"
// @Success 200 {object} dto.QuestionResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Router /api/v1/questions/{id} [get]
func (h *QuestionHandler) GetQuestion(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid question ID format",
			Code:    http.StatusBadRequest,
		})
	}

	question, err := h.service.GetByID(c.Request().Context(), id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, dto.ErrorResponse{
			Error:   "not_found",
			Message: "Question not found",
			Code:    http.StatusNotFound,
		})
	}

	return c.JSON(http.StatusOK, question)
}

// ListQuestions handles GET /api/v1/questions
// @Summary List questions with filtering and pagination
// @Description Get a paginated list of questions with optional filters
// @Tags Questions
// @Produce json
// @Param subject_id query string false "Filter by subject ID"
// @Param topic_id query string false "Filter by topic ID"
// @Param difficulty query string false "Filter by difficulty (easy, medium, hard)"
// @Param question_type query string false "Filter by question type"
// @Param search query string false "Search in title"
// @Param page query int false "Page number (default: 1)"
// @Param page_size query int false "Items per page (default: 20, max: 100)"
// @Success 200 {object} dto.QuestionListResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/questions [get]
func (h *QuestionHandler) ListQuestions(c echo.Context) error {
	filter := dto.QuestionFilter{
		Difficulty:   c.QueryParam("difficulty"),
		QuestionType: c.QueryParam("question_type"),
		Search:       c.QueryParam("search"),
		Page:         parseIntOrDefault(c.QueryParam("page"), 1),
		PageSize:     parseIntOrDefault(c.QueryParam("page_size"), 20),
	}

	// Parse optional UUID filters
	if subjectID := c.QueryParam("subject_id"); subjectID != "" {
		if id, err := uuid.Parse(subjectID); err == nil {
			filter.SubjectID = &id
		}
	}
	if topicID := c.QueryParam("topic_id"); topicID != "" {
		if id, err := uuid.Parse(topicID); err == nil {
			filter.TopicID = &id
		}
	}

	result, err := h.service.List(c.Request().Context(), filter)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "internal_error",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
	}

	return c.JSON(http.StatusOK, result)
}

// UpdateQuestion handles PUT /api/v1/questions/:id
// @Summary Update a question
// @Description Update an existing question
// @Tags Questions
// @Accept json
// @Produce json
// @Param id path string true "Question ID"
// @Param request body dto.UpdateQuestionRequest true "Updated question data"
// @Success 200 {object} dto.QuestionResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Router /api/v1/questions/{id} [put]
func (h *QuestionHandler) UpdateQuestion(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid question ID format",
			Code:    http.StatusBadRequest,
		})
	}

	var req dto.UpdateQuestionRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body: " + err.Error(),
			Code:    http.StatusBadRequest,
		})
	}

	question, err := h.service.Update(c.Request().Context(), id, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, dto.ErrorResponse{
			Error:   "not_found",
			Message: err.Error(),
			Code:    http.StatusNotFound,
		})
	}

	return c.JSON(http.StatusOK, question)
}

// DeleteQuestion handles DELETE /api/v1/questions/:id
// @Summary Delete a question
// @Description Delete a question and its associated options
// @Tags Questions
// @Param id path string true "Question ID"
// @Success 200 {object} dto.SuccessResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/questions/{id} [delete]
func (h *QuestionHandler) DeleteQuestion(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid question ID format",
			Code:    http.StatusBadRequest,
		})
	}

	if err := h.service.Delete(c.Request().Context(), id); err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "internal_error",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
	}

	return c.JSON(http.StatusOK, dto.SuccessResponse{
		Message: "Question deleted successfully",
		ID:      id.String(),
	})
}

// GenerateExam handles POST /api/v1/exams/generate
// @Summary Generate an exam paper
// @Description Generate a random exam paper based on criteria
// @Tags Exams
// @Accept json
// @Produce json
// @Param request body dto.GenerateExamRequest true "Exam generation criteria"
// @Success 200 {object} dto.GenerateExamResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/exams/generate [post]
func (h *QuestionHandler) GenerateExam(c echo.Context) error {
	var req dto.GenerateExamRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body: " + err.Error(),
			Code:    http.StatusBadRequest,
		})
	}

	// Validate request
	if len(req.DifficultyDistribution) == 0 {
		return echo.NewHTTPError(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: "Difficulty distribution is required",
			Code:    http.StatusBadRequest,
		})
	}

	exam, err := h.service.GenerateExam(c.Request().Context(), &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "internal_error",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
	}

	return c.JSON(http.StatusOK, exam)
}

// parseIntOrDefault parses a string to int with a default value
func parseIntOrDefault(s string, defaultVal int) int {
	if s == "" {
		return defaultVal
	}
	v, err := strconv.Atoi(s)
	if err != nil {
		return defaultVal
	}
	return v
}
