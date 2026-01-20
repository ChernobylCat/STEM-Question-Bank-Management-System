package domain

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/datatypes"
)

// ContentBlock represents a single block in mixed content
type ContentBlock struct {
	Type    string `json:"type"`              // "paragraph", "equation", "image"
	Content string `json:"content,omitempty"` // Text/LaTeX content
	Display bool   `json:"display,omitempty"` // For equations: true = block, false = inline
	URL     string `json:"url,omitempty"`     // For images
	Alt     string `json:"alt,omitempty"`     // Image alt text
}

// QuestionContent wraps the blocks array for JSON storage
type QuestionContent struct {
	Blocks []ContentBlock `json:"blocks"`
}

// Question represents a question in the bank
type Question struct {
	ID           uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Title        string         `gorm:"size:500;not null" json:"title"`
	Content      datatypes.JSON `gorm:"type:jsonb;not null" json:"content"`
	QuestionType string         `gorm:"column:question_type;size:50;not null" json:"question_type"`
	Difficulty   string         `gorm:"size:20;not null" json:"difficulty"`
	Explanation  datatypes.JSON `gorm:"type:jsonb" json:"explanation,omitempty"`
	Options      []QuestionOption `gorm:"foreignKey:QuestionID;constraint:OnDelete:CASCADE" json:"options,omitempty"`
	Taxonomies   []Taxonomy     `gorm:"many2many:question_tags" json:"taxonomies,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
}

// TableName specifies the table name for Question
func (Question) TableName() string {
	return "questions"
}

// QuestionOption represents an answer option for multiple choice questions
type QuestionOption struct {
	ID         uuid.UUID      `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	QuestionID uuid.UUID      `gorm:"type:uuid;not null" json:"question_id"`
	Content    datatypes.JSON `gorm:"type:jsonb;not null" json:"content"`
	IsCorrect  bool           `gorm:"not null;default:false" json:"is_correct"`
	OrderIndex int            `gorm:"not null;default:0" json:"order_index"`
	CreatedAt  time.Time      `json:"created_at"`
}

// TableName specifies the table name for QuestionOption
func (QuestionOption) TableName() string {
	return "question_options"
}

// Taxonomy represents subjects and topics in a hierarchical structure
type Taxonomy struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name      string     `gorm:"size:255;not null" json:"name"`
	Type      string     `gorm:"size:50;not null" json:"type"` // "subject" or "topic"
	ParentID  *uuid.UUID `gorm:"type:uuid" json:"parent_id,omitempty"`
	Parent    *Taxonomy  `gorm:"foreignKey:ParentID" json:"parent,omitempty"`
	Children  []Taxonomy `gorm:"foreignKey:ParentID" json:"children,omitempty"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
}

// TableName specifies the table name for Taxonomy
func (Taxonomy) TableName() string {
	return "taxonomies"
}

// QuestionType constants
const (
	QuestionTypeMultipleChoice = "multiple_choice"
	QuestionTypeEssay          = "essay"
	QuestionTypeFillBlank      = "fill_blank"
)

// Difficulty constants
const (
	DifficultyEasy   = "easy"
	DifficultyMedium = "medium"
	DifficultyHard   = "hard"
)

// TaxonomyType constants
const (
	TaxonomyTypeSubject = "subject"
	TaxonomyTypeTopic   = "topic"
)

// ValidQuestionTypes returns all valid question types
func ValidQuestionTypes() []string {
	return []string{QuestionTypeMultipleChoice, QuestionTypeEssay, QuestionTypeFillBlank}
}

// ValidDifficulties returns all valid difficulty levels
func ValidDifficulties() []string {
	return []string{DifficultyEasy, DifficultyMedium, DifficultyHard}
}
