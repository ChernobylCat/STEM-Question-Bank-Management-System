package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/question-bank/backend/internal/domain"
	"gorm.io/gorm"
)

// TaxonomyRepository handles database operations for taxonomies
type TaxonomyRepository struct {
	db *gorm.DB
}

// NewTaxonomyRepository creates a new TaxonomyRepository
func NewTaxonomyRepository(db *gorm.DB) *TaxonomyRepository {
	return &TaxonomyRepository{db: db}
}

// Create creates a new taxonomy
func (r *TaxonomyRepository) Create(ctx context.Context, taxonomy *domain.Taxonomy) error {
	return r.db.WithContext(ctx).Create(taxonomy).Error
}

// GetByID retrieves a taxonomy by its ID
func (r *TaxonomyRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Taxonomy, error) {
	var taxonomy domain.Taxonomy
	err := r.db.WithContext(ctx).
		Preload("Parent").
		Preload("Children").
		First(&taxonomy, "id = ?", id).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("taxonomy not found")
		}
		return nil, err
	}
	return &taxonomy, nil
}

// List retrieves all taxonomies optionally filtered by type
func (r *TaxonomyRepository) List(ctx context.Context, taxonomyType string) ([]domain.Taxonomy, error) {
	var taxonomies []domain.Taxonomy
	query := r.db.WithContext(ctx)

	if taxonomyType != "" {
		query = query.Where("type = ?", taxonomyType)
	}

	err := query.Order("name ASC").Find(&taxonomies).Error
	if err != nil {
		return nil, err
	}
	return taxonomies, nil
}

// GetTree retrieves the full taxonomy tree (subjects with their topics)
func (r *TaxonomyRepository) GetTree(ctx context.Context) ([]domain.Taxonomy, error) {
	var subjects []domain.Taxonomy

	err := r.db.WithContext(ctx).
		Where("type = ? AND parent_id IS NULL", domain.TaxonomyTypeSubject).
		Preload("Children", func(db *gorm.DB) *gorm.DB {
			return db.Order("name ASC")
		}).
		Order("name ASC").
		Find(&subjects).Error

	if err != nil {
		return nil, err
	}
	return subjects, nil
}

// Update updates an existing taxonomy
func (r *TaxonomyRepository) Update(ctx context.Context, taxonomy *domain.Taxonomy) error {
	return r.db.WithContext(ctx).Save(taxonomy).Error
}

// Delete deletes a taxonomy by its ID
func (r *TaxonomyRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&domain.Taxonomy{}, "id = ?", id).Error
}

// GetByIDs retrieves multiple taxonomies by their IDs
func (r *TaxonomyRepository) GetByIDs(ctx context.Context, ids []uuid.UUID) ([]domain.Taxonomy, error) {
	var taxonomies []domain.Taxonomy
	err := r.db.WithContext(ctx).
		Where("id IN ?", ids).
		Find(&taxonomies).Error
	if err != nil {
		return nil, err
	}
	return taxonomies, nil
}
