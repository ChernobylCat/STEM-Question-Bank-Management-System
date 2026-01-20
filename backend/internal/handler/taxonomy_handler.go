package handler

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/question-bank/backend/internal/dto"
	"github.com/question-bank/backend/internal/service"
)

// TaxonomyHandler handles HTTP requests for taxonomies
type TaxonomyHandler struct {
	service *service.TaxonomyService
}

// NewTaxonomyHandler creates a new TaxonomyHandler
func NewTaxonomyHandler(service *service.TaxonomyService) *TaxonomyHandler {
	return &TaxonomyHandler{service: service}
}

// CreateTaxonomy handles POST /api/v1/taxonomies
// @Summary Create a new taxonomy
// @Description Create a new subject or topic
// @Tags Taxonomies
// @Accept json
// @Produce json
// @Param request body dto.CreateTaxonomyRequest true "Taxonomy data"
// @Success 201 {object} dto.TaxonomyResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/taxonomies [post]
func (h *TaxonomyHandler) CreateTaxonomy(c echo.Context) error {
	var req dto.CreateTaxonomyRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body: " + err.Error(),
			Code:    http.StatusBadRequest,
		})
	}

	// Validate
	if req.Name == "" {
		return echo.NewHTTPError(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: "Name is required",
			Code:    http.StatusBadRequest,
		})
	}
	if req.Type != "subject" && req.Type != "topic" {
		return echo.NewHTTPError(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "validation_error",
			Message: "Type must be 'subject' or 'topic'",
			Code:    http.StatusBadRequest,
		})
	}

	taxonomy, err := h.service.Create(c.Request().Context(), &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "internal_error",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
	}

	return c.JSON(http.StatusCreated, taxonomy)
}

// GetTaxonomy handles GET /api/v1/taxonomies/:id
// @Summary Get a taxonomy by ID
// @Description Retrieve a taxonomy with its children
// @Tags Taxonomies
// @Produce json
// @Param id path string true "Taxonomy ID"
// @Success 200 {object} dto.TaxonomyResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Router /api/v1/taxonomies/{id} [get]
func (h *TaxonomyHandler) GetTaxonomy(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid taxonomy ID format",
			Code:    http.StatusBadRequest,
		})
	}

	taxonomy, err := h.service.GetByID(c.Request().Context(), id)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, dto.ErrorResponse{
			Error:   "not_found",
			Message: "Taxonomy not found",
			Code:    http.StatusNotFound,
		})
	}

	return c.JSON(http.StatusOK, taxonomy)
}

// ListTaxonomies handles GET /api/v1/taxonomies
// @Summary List all taxonomies
// @Description Get all taxonomies optionally filtered by type
// @Tags Taxonomies
// @Produce json
// @Param type query string false "Filter by type (subject, topic)"
// @Success 200 {array} dto.TaxonomyResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/taxonomies [get]
func (h *TaxonomyHandler) ListTaxonomies(c echo.Context) error {
	taxonomyType := c.QueryParam("type")

	taxonomies, err := h.service.List(c.Request().Context(), taxonomyType)
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "internal_error",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
	}

	return c.JSON(http.StatusOK, taxonomies)
}

// GetTaxonomyTree handles GET /api/v1/taxonomies/tree
// @Summary Get taxonomy tree
// @Description Get the full hierarchy of subjects and their topics
// @Tags Taxonomies
// @Produce json
// @Success 200 {object} dto.TaxonomyTreeResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/taxonomies/tree [get]
func (h *TaxonomyHandler) GetTaxonomyTree(c echo.Context) error {
	tree, err := h.service.GetTree(c.Request().Context())
	if err != nil {
		return echo.NewHTTPError(http.StatusInternalServerError, dto.ErrorResponse{
			Error:   "internal_error",
			Message: err.Error(),
			Code:    http.StatusInternalServerError,
		})
	}

	return c.JSON(http.StatusOK, tree)
}

// UpdateTaxonomy handles PUT /api/v1/taxonomies/:id
// @Summary Update a taxonomy
// @Description Update an existing taxonomy name
// @Tags Taxonomies
// @Accept json
// @Produce json
// @Param id path string true "Taxonomy ID"
// @Param request body dto.UpdateTaxonomyRequest true "Updated taxonomy data"
// @Success 200 {object} dto.TaxonomyResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 404 {object} dto.ErrorResponse
// @Router /api/v1/taxonomies/{id} [put]
func (h *TaxonomyHandler) UpdateTaxonomy(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid taxonomy ID format",
			Code:    http.StatusBadRequest,
		})
	}

	var req dto.UpdateTaxonomyRequest
	if err := c.Bind(&req); err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_request",
			Message: "Invalid request body: " + err.Error(),
			Code:    http.StatusBadRequest,
		})
	}

	taxonomy, err := h.service.Update(c.Request().Context(), id, &req)
	if err != nil {
		return echo.NewHTTPError(http.StatusNotFound, dto.ErrorResponse{
			Error:   "not_found",
			Message: err.Error(),
			Code:    http.StatusNotFound,
		})
	}

	return c.JSON(http.StatusOK, taxonomy)
}

// DeleteTaxonomy handles DELETE /api/v1/taxonomies/:id
// @Summary Delete a taxonomy
// @Description Delete a taxonomy (cascades to children if subject)
// @Tags Taxonomies
// @Param id path string true "Taxonomy ID"
// @Success 200 {object} dto.SuccessResponse
// @Failure 400 {object} dto.ErrorResponse
// @Failure 500 {object} dto.ErrorResponse
// @Router /api/v1/taxonomies/{id} [delete]
func (h *TaxonomyHandler) DeleteTaxonomy(c echo.Context) error {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return echo.NewHTTPError(http.StatusBadRequest, dto.ErrorResponse{
			Error:   "invalid_id",
			Message: "Invalid taxonomy ID format",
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
		Message: "Taxonomy deleted successfully",
		ID:      id.String(),
	})
}
