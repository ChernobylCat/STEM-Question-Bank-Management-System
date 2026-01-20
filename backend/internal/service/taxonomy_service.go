package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/question-bank/backend/internal/domain"
	"github.com/question-bank/backend/internal/dto"
	"github.com/question-bank/backend/internal/repository"
)

// TaxonomyService handles business logic for taxonomies
type TaxonomyService struct {
	repo *repository.TaxonomyRepository
}

// NewTaxonomyService creates a new TaxonomyService
func NewTaxonomyService(repo *repository.TaxonomyRepository) *TaxonomyService {
	return &TaxonomyService{repo: repo}
}

// Create creates a new taxonomy
func (s *TaxonomyService) Create(ctx context.Context, req *dto.CreateTaxonomyRequest) (*dto.TaxonomyResponse, error) {
	taxonomy := &domain.Taxonomy{
		Name:     req.Name,
		Type:     req.Type,
		ParentID: req.ParentID,
	}

	if err := s.repo.Create(ctx, taxonomy); err != nil {
		return nil, err
	}

	return s.toTaxonomyResponse(taxonomy), nil
}

// GetByID retrieves a taxonomy by its ID
func (s *TaxonomyService) GetByID(ctx context.Context, id uuid.UUID) (*dto.TaxonomyResponse, error) {
	taxonomy, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.toTaxonomyResponse(taxonomy), nil
}

// List retrieves all taxonomies optionally filtered by type
func (s *TaxonomyService) List(ctx context.Context, taxonomyType string) ([]dto.TaxonomyResponse, error) {
	taxonomies, err := s.repo.List(ctx, taxonomyType)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.TaxonomyResponse, len(taxonomies))
	for i, t := range taxonomies {
		responses[i] = *s.toTaxonomyResponse(&t)
	}
	return responses, nil
}

// GetTree retrieves the full taxonomy tree (subjects with their topics)
func (s *TaxonomyService) GetTree(ctx context.Context) (*dto.TaxonomyTreeResponse, error) {
	subjects, err := s.repo.GetTree(ctx)
	if err != nil {
		return nil, err
	}

	responses := make([]dto.TaxonomyResponse, len(subjects))
	for i, subject := range subjects {
		children := make([]dto.TaxonomyResponse, len(subject.Children))
		for j, child := range subject.Children {
			children[j] = *s.toTaxonomyResponse(&child)
		}
		responses[i] = dto.TaxonomyResponse{
			ID:       subject.ID,
			Name:     subject.Name,
			Type:     subject.Type,
			Children: children,
		}
	}

	return &dto.TaxonomyTreeResponse{
		Subjects: responses,
	}, nil
}

// Update updates an existing taxonomy
func (s *TaxonomyService) Update(ctx context.Context, id uuid.UUID, req *dto.UpdateTaxonomyRequest) (*dto.TaxonomyResponse, error) {
	taxonomy, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	taxonomy.Name = req.Name

	if err := s.repo.Update(ctx, taxonomy); err != nil {
		return nil, err
	}

	return s.toTaxonomyResponse(taxonomy), nil
}

// Delete deletes a taxonomy
func (s *TaxonomyService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.repo.Delete(ctx, id)
}

// toTaxonomyResponse converts a domain taxonomy to a response DTO
func (s *TaxonomyService) toTaxonomyResponse(t *domain.Taxonomy) *dto.TaxonomyResponse {
	response := &dto.TaxonomyResponse{
		ID:       t.ID,
		Name:     t.Name,
		Type:     t.Type,
		ParentID: t.ParentID,
	}

	if len(t.Children) > 0 {
		response.Children = make([]dto.TaxonomyResponse, len(t.Children))
		for i, child := range t.Children {
			response.Children[i] = *s.toTaxonomyResponse(&child)
		}
	}

	return response
}
