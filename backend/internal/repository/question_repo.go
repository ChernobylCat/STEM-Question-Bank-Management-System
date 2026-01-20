package repository

import (
	"context"
	"errors"
	"math/rand"
	"time"

	"github.com/google/uuid"
	"github.com/question-bank/backend/internal/domain"
	"github.com/question-bank/backend/internal/dto"
	"gorm.io/gorm"
)

// QuestionRepository handles database operations for questions
type QuestionRepository struct {
	db *gorm.DB
}

// NewQuestionRepository creates a new QuestionRepository
func NewQuestionRepository(db *gorm.DB) *QuestionRepository {
	return &QuestionRepository{db: db}
}

// Create creates a new question with its options and taxonomy associations
func (r *QuestionRepository) Create(ctx context.Context, question *domain.Question) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Create the question
		if err := tx.Create(question).Error; err != nil {
			return err
		}
		return nil
	})
}

// GetByID retrieves a question by its ID with all associations
func (r *QuestionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Question, error) {
	var question domain.Question
	err := r.db.WithContext(ctx).
		Preload("Options", func(db *gorm.DB) *gorm.DB {
			return db.Order("order_index ASC")
		}).
		Preload("Taxonomies").
		Preload("Taxonomies.Parent").
		First(&question, "id = ?", id).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("question not found")
		}
		return nil, err
	}
	return &question, nil
}

// List retrieves questions with filtering and pagination
func (r *QuestionRepository) List(ctx context.Context, filter dto.QuestionFilter) ([]domain.Question, int64, error) {
	var questions []domain.Question
	var totalCount int64

	query := r.db.WithContext(ctx).Model(&domain.Question{})

	// Apply filters
	if filter.Difficulty != "" {
		query = query.Where("difficulty = ?", filter.Difficulty)
	}
	if filter.QuestionType != "" {
		query = query.Where("question_type = ?", filter.QuestionType)
	}
	if filter.Search != "" {
		searchPattern := "%" + filter.Search + "%"
		query = query.Where("title ILIKE ?", searchPattern)
	}

	// Filter by taxonomy (subject or topic)
	if filter.SubjectID != nil || filter.TopicID != nil {
		query = query.Joins("JOIN question_tags qt ON qt.question_id = questions.id")
		if filter.TopicID != nil {
			query = query.Where("qt.taxonomy_id = ?", *filter.TopicID)
		} else if filter.SubjectID != nil {
			// Get all topics under this subject
			query = query.Where("qt.taxonomy_id IN (SELECT id FROM taxonomies WHERE parent_id = ?)", *filter.SubjectID)
		}
	}

	// Get total count
	if err := query.Count(&totalCount).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}

	offset := (page - 1) * pageSize

	err := query.
		Preload("Options", func(db *gorm.DB) *gorm.DB {
			return db.Order("order_index ASC")
		}).
		Preload("Taxonomies").
		Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&questions).Error

	if err != nil {
		return nil, 0, err
	}

	return questions, totalCount, nil
}

// Update updates a question and its associations
func (r *QuestionRepository) Update(ctx context.Context, question *domain.Question) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Update the question
		if err := tx.Save(question).Error; err != nil {
			return err
		}
		return nil
	})
}

// Delete deletes a question and its associations
func (r *QuestionRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Delete options first (cascade should handle this, but explicit for safety)
		if err := tx.Where("question_id = ?", id).Delete(&domain.QuestionOption{}).Error; err != nil {
			return err
		}

		// Delete taxonomy associations
		if err := tx.Exec("DELETE FROM question_tags WHERE question_id = ?", id).Error; err != nil {
			return err
		}

		// Delete the question
		if err := tx.Delete(&domain.Question{}, "id = ?", id).Error; err != nil {
			return err
		}

		return nil
	})
}

// UpdateOptions updates the options for a question
func (r *QuestionRepository) UpdateOptions(ctx context.Context, questionID uuid.UUID, options []domain.QuestionOption) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Delete existing options
		if err := tx.Where("question_id = ?", questionID).Delete(&domain.QuestionOption{}).Error; err != nil {
			return err
		}

		// Create new options
		for i := range options {
			options[i].QuestionID = questionID
			options[i].OrderIndex = i
		}

		if len(options) > 0 {
			if err := tx.Create(&options).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// UpdateTaxonomies updates the taxonomy associations for a question
func (r *QuestionRepository) UpdateTaxonomies(ctx context.Context, questionID uuid.UUID, taxonomyIDs []uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Delete existing associations
		if err := tx.Exec("DELETE FROM question_tags WHERE question_id = ?", questionID).Error; err != nil {
			return err
		}

		// Create new associations
		for _, taxID := range taxonomyIDs {
			if err := tx.Exec("INSERT INTO question_tags (question_id, taxonomy_id) VALUES (?, ?)", questionID, taxID).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

// GetRandomByFilter retrieves random questions based on filters for exam generation
func (r *QuestionRepository) GetRandomByFilter(ctx context.Context, filter dto.GenerateExamRequest) ([]domain.Question, error) {
	var allQuestions []domain.Question

	// Process each difficulty level
	for difficulty, count := range filter.DifficultyDistribution {
		if count <= 0 {
			continue
		}

		var questions []domain.Question
		query := r.db.WithContext(ctx).Model(&domain.Question{}).
			Where("difficulty = ?", difficulty)

		// Filter by subject/topics
		if filter.SubjectID != nil || len(filter.TopicIDs) > 0 {
			query = query.Joins("JOIN question_tags qt ON qt.question_id = questions.id")
			if len(filter.TopicIDs) > 0 {
				query = query.Where("qt.taxonomy_id IN ?", filter.TopicIDs)
			} else if filter.SubjectID != nil {
				query = query.Where("qt.taxonomy_id IN (SELECT id FROM taxonomies WHERE parent_id = ?)", *filter.SubjectID)
			}
		}

		// Filter by question types
		if len(filter.QuestionTypes) > 0 {
			query = query.Where("question_type IN ?", filter.QuestionTypes)
		}

		// Get matching questions
		if err := query.
			Preload("Options", func(db *gorm.DB) *gorm.DB {
				return db.Order("order_index ASC")
			}).
			Preload("Taxonomies").
			Find(&questions).Error; err != nil {
			return nil, err
		}

		// Randomly select the required count
		selected := randomSelect(questions, count)
		allQuestions = append(allQuestions, selected...)
	}

	return allQuestions, nil
}

// randomSelect randomly selects n items from a slice
func randomSelect(questions []domain.Question, n int) []domain.Question {
	if n >= len(questions) {
		return questions
	}

	// Shuffle using Fisher-Yates algorithm
	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	shuffled := make([]domain.Question, len(questions))
	copy(shuffled, questions)

	for i := len(shuffled) - 1; i > 0; i-- {
		j := rng.Intn(i + 1)
		shuffled[i], shuffled[j] = shuffled[j], shuffled[i]
	}

	return shuffled[:n]
}
