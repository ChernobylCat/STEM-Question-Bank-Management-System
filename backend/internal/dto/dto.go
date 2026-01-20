package dto

import (
	"github.com/google/uuid"
	"github.com/question-bank/backend/internal/domain"
)

// ============================================
// Question DTOs
// ============================================

// CreateQuestionRequest represents the request body for creating a question
type CreateQuestionRequest struct {
	Title        string                  `json:"title" validate:"required,min=1,max=500"`
	Content      domain.QuestionContent  `json:"content" validate:"required"`
	QuestionType string                  `json:"question_type" validate:"required,oneof=multiple_choice essay fill_blank"`
	Difficulty   string                  `json:"difficulty" validate:"required,oneof=easy medium hard"`
	Explanation  *domain.QuestionContent `json:"explanation,omitempty"`
	Options      []CreateOptionRequest   `json:"options,omitempty"`
	TaxonomyIDs  []uuid.UUID             `json:"taxonomy_ids,omitempty"`
}

// CreateOptionRequest represents an option in the create question request
type CreateOptionRequest struct {
	Content   domain.QuestionContent `json:"content" validate:"required"`
	IsCorrect bool                   `json:"is_correct"`
}

// UpdateQuestionRequest represents the request body for updating a question
type UpdateQuestionRequest struct {
	Title        *string                 `json:"title,omitempty" validate:"omitempty,min=1,max=500"`
	Content      *domain.QuestionContent `json:"content,omitempty"`
	QuestionType *string                 `json:"question_type,omitempty" validate:"omitempty,oneof=multiple_choice essay fill_blank"`
	Difficulty   *string                 `json:"difficulty,omitempty" validate:"omitempty,oneof=easy medium hard"`
	Explanation  *domain.QuestionContent `json:"explanation,omitempty"`
	Options      []UpdateOptionRequest   `json:"options,omitempty"`
	TaxonomyIDs  []uuid.UUID             `json:"taxonomy_ids,omitempty"`
}

// UpdateOptionRequest represents an option in the update question request
type UpdateOptionRequest struct {
	ID        *uuid.UUID             `json:"id,omitempty"` // nil = create new, set = update existing
	Content   domain.QuestionContent `json:"content" validate:"required"`
	IsCorrect bool                   `json:"is_correct"`
}

// QuestionResponse represents the response body for a question
type QuestionResponse struct {
	ID           uuid.UUID              `json:"id"`
	Title        string                 `json:"title"`
	Content      domain.QuestionContent `json:"content"`
	QuestionType string                 `json:"question_type"`
	Difficulty   string                 `json:"difficulty"`
	Explanation  *domain.QuestionContent `json:"explanation,omitempty"`
	Options      []OptionResponse       `json:"options,omitempty"`
	Taxonomies   []TaxonomyResponse     `json:"taxonomies,omitempty"`
	CreatedAt    string                 `json:"created_at"`
	UpdatedAt    string                 `json:"updated_at"`
}

// OptionResponse represents an option in the question response
type OptionResponse struct {
	ID        uuid.UUID              `json:"id"`
	Content   domain.QuestionContent `json:"content"`
	IsCorrect bool                   `json:"is_correct"`
}

// QuestionListResponse represents a paginated list of questions
type QuestionListResponse struct {
	Questions  []QuestionResponse `json:"questions"`
	TotalCount int64              `json:"total_count"`
	Page       int                `json:"page"`
	PageSize   int                `json:"page_size"`
	TotalPages int                `json:"total_pages"`
}

// QuestionFilter represents filtering options for listing questions
type QuestionFilter struct {
	SubjectID    *uuid.UUID `query:"subject_id"`
	TopicID      *uuid.UUID `query:"topic_id"`
	Difficulty   string     `query:"difficulty"`
	QuestionType string     `query:"question_type"`
	Search       string     `query:"search"`
	Page         int        `query:"page"`
	PageSize     int        `query:"page_size"`
}

// ============================================
// Taxonomy DTOs
// ============================================

// CreateTaxonomyRequest represents the request body for creating a taxonomy
type CreateTaxonomyRequest struct {
	Name     string     `json:"name" validate:"required,min=1,max=255"`
	Type     string     `json:"type" validate:"required,oneof=subject topic"`
	ParentID *uuid.UUID `json:"parent_id,omitempty"`
}

// UpdateTaxonomyRequest represents the request body for updating a taxonomy
type UpdateTaxonomyRequest struct {
	Name string `json:"name" validate:"required,min=1,max=255"`
}

// TaxonomyResponse represents the response body for a taxonomy
type TaxonomyResponse struct {
	ID       uuid.UUID          `json:"id"`
	Name     string             `json:"name"`
	Type     string             `json:"type"`
	ParentID *uuid.UUID         `json:"parent_id,omitempty"`
	Children []TaxonomyResponse `json:"children,omitempty"`
}

// TaxonomyTreeResponse represents a tree structure of taxonomies
type TaxonomyTreeResponse struct {
	Subjects []TaxonomyResponse `json:"subjects"`
}

// ============================================
// Exam Generation DTOs
// ============================================

// GenerateExamRequest represents the request body for generating an exam
type GenerateExamRequest struct {
	SubjectID              *uuid.UUID      `json:"subject_id,omitempty"`
	TopicIDs               []uuid.UUID     `json:"topic_ids,omitempty"`
	DifficultyDistribution map[string]int  `json:"difficulty_distribution" validate:"required"`
	QuestionTypes          []string        `json:"question_types,omitempty"`
	TotalQuestions         int             `json:"total_questions" validate:"required,min=1,max=100"`
}

// GenerateExamResponse represents the generated exam paper
type GenerateExamResponse struct {
	Questions      []QuestionResponse `json:"questions"`
	TotalQuestions int                `json:"total_questions"`
	Distribution   ExamDistribution   `json:"distribution"`
}

// ExamDistribution shows the actual distribution of the generated exam
type ExamDistribution struct {
	ByDifficulty map[string]int `json:"by_difficulty"`
	ByType       map[string]int `json:"by_type"`
	ByTopic      map[string]int `json:"by_topic"`
}

// ============================================
// Common DTOs
// ============================================

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message,omitempty"`
	Code    int    `json:"code"`
}

// SuccessResponse represents a success response
type SuccessResponse struct {
	Message string `json:"message"`
	ID      string `json:"id,omitempty"`
}
