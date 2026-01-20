package service

import (
	"context"
	"encoding/json"

	"github.com/google/uuid"
	"github.com/question-bank/backend/internal/domain"
	"github.com/question-bank/backend/internal/dto"
	"github.com/question-bank/backend/internal/repository"
	"gorm.io/datatypes"
)

// QuestionService handles business logic for questions
type QuestionService struct {
	questionRepo *repository.QuestionRepository
	taxonomyRepo *repository.TaxonomyRepository
}

// NewQuestionService creates a new QuestionService
func NewQuestionService(questionRepo *repository.QuestionRepository, taxonomyRepo *repository.TaxonomyRepository) *QuestionService {
	return &QuestionService{
		questionRepo: questionRepo,
		taxonomyRepo: taxonomyRepo,
	}
}

// Create creates a new question
func (s *QuestionService) Create(ctx context.Context, req *dto.CreateQuestionRequest) (*dto.QuestionResponse, error) {
	// Convert content to JSON
	contentJSON, err := json.Marshal(req.Content)
	if err != nil {
		return nil, err
	}

	var explanationJSON datatypes.JSON
	if req.Explanation != nil {
		explanationJSON, err = json.Marshal(req.Explanation)
		if err != nil {
			return nil, err
		}
	}

	// Create domain object
	question := &domain.Question{
		Title:        req.Title,
		Content:      datatypes.JSON(contentJSON),
		QuestionType: req.QuestionType,
		Difficulty:   req.Difficulty,
		Explanation:  explanationJSON,
	}

	// Create options
	for i, optReq := range req.Options {
		optContentJSON, err := json.Marshal(optReq.Content)
		if err != nil {
			return nil, err
		}
		question.Options = append(question.Options, domain.QuestionOption{
			Content:    datatypes.JSON(optContentJSON),
			IsCorrect:  optReq.IsCorrect,
			OrderIndex: i,
		})
	}

	// Create the question
	if err := s.questionRepo.Create(ctx, question); err != nil {
		return nil, err
	}

	// Associate taxonomies if provided
	if len(req.TaxonomyIDs) > 0 {
		if err := s.questionRepo.UpdateTaxonomies(ctx, question.ID, req.TaxonomyIDs); err != nil {
			return nil, err
		}
	}

	// Fetch the created question with associations
	return s.GetByID(ctx, question.ID)
}

// GetByID retrieves a question by its ID
func (s *QuestionService) GetByID(ctx context.Context, id uuid.UUID) (*dto.QuestionResponse, error) {
	question, err := s.questionRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.toQuestionResponse(question), nil
}

// List retrieves questions with filtering and pagination
func (s *QuestionService) List(ctx context.Context, filter dto.QuestionFilter) (*dto.QuestionListResponse, error) {
	questions, totalCount, err := s.questionRepo.List(ctx, filter)
	if err != nil {
		return nil, err
	}

	// Set defaults
	page := filter.Page
	if page < 1 {
		page = 1
	}
	pageSize := filter.PageSize
	if pageSize < 1 {
		pageSize = 20
	}

	// Calculate total pages
	totalPages := int(totalCount) / pageSize
	if int(totalCount)%pageSize > 0 {
		totalPages++
	}

	// Convert to response
	responses := make([]dto.QuestionResponse, len(questions))
	for i, q := range questions {
		responses[i] = *s.toQuestionResponse(&q)
	}

	return &dto.QuestionListResponse{
		Questions:  responses,
		TotalCount: totalCount,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}, nil
}

// Update updates an existing question
func (s *QuestionService) Update(ctx context.Context, id uuid.UUID, req *dto.UpdateQuestionRequest) (*dto.QuestionResponse, error) {
	question, err := s.questionRepo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	// Update fields if provided
	if req.Title != nil {
		question.Title = *req.Title
	}
	if req.Content != nil {
		contentJSON, err := json.Marshal(req.Content)
		if err != nil {
			return nil, err
		}
		question.Content = datatypes.JSON(contentJSON)
	}
	if req.QuestionType != nil {
		question.QuestionType = *req.QuestionType
	}
	if req.Difficulty != nil {
		question.Difficulty = *req.Difficulty
	}
	if req.Explanation != nil {
		explanationJSON, err := json.Marshal(req.Explanation)
		if err != nil {
			return nil, err
		}
		question.Explanation = datatypes.JSON(explanationJSON)
	}

	// Update the question
	if err := s.questionRepo.Update(ctx, question); err != nil {
		return nil, err
	}

	// Update options if provided
	if req.Options != nil {
		var options []domain.QuestionOption
		for i, optReq := range req.Options {
			optContentJSON, err := json.Marshal(optReq.Content)
			if err != nil {
				return nil, err
			}
			opt := domain.QuestionOption{
				QuestionID: id,
				Content:    datatypes.JSON(optContentJSON),
				IsCorrect:  optReq.IsCorrect,
				OrderIndex: i,
			}
			if optReq.ID != nil {
				opt.ID = *optReq.ID
			}
			options = append(options, opt)
		}
		if err := s.questionRepo.UpdateOptions(ctx, id, options); err != nil {
			return nil, err
		}
	}

	// Update taxonomies if provided
	if req.TaxonomyIDs != nil {
		if err := s.questionRepo.UpdateTaxonomies(ctx, id, req.TaxonomyIDs); err != nil {
			return nil, err
		}
	}

	// Fetch and return updated question
	return s.GetByID(ctx, id)
}

// Delete deletes a question
func (s *QuestionService) Delete(ctx context.Context, id uuid.UUID) error {
	return s.questionRepo.Delete(ctx, id)
}

// GenerateExam generates an exam paper based on the provided criteria
func (s *QuestionService) GenerateExam(ctx context.Context, req *dto.GenerateExamRequest) (*dto.GenerateExamResponse, error) {
	questions, err := s.questionRepo.GetRandomByFilter(ctx, *req)
	if err != nil {
		return nil, err
	}

	// Build distribution stats
	distribution := dto.ExamDistribution{
		ByDifficulty: make(map[string]int),
		ByType:       make(map[string]int),
		ByTopic:      make(map[string]int),
	}

	responses := make([]dto.QuestionResponse, len(questions))
	for i, q := range questions {
		responses[i] = *s.toQuestionResponse(&q)

		// Update distribution
		distribution.ByDifficulty[q.Difficulty]++
		distribution.ByType[q.QuestionType]++

		for _, t := range q.Taxonomies {
			if t.Type == domain.TaxonomyTypeTopic {
				distribution.ByTopic[t.Name]++
			}
		}
	}

	return &dto.GenerateExamResponse{
		Questions:      responses,
		TotalQuestions: len(responses),
		Distribution:   distribution,
	}, nil
}

// toQuestionResponse converts a domain question to a response DTO
func (s *QuestionService) toQuestionResponse(q *domain.Question) *dto.QuestionResponse {
	// Parse content
	var content domain.QuestionContent
	_ = json.Unmarshal(q.Content, &content)

	// Parse explanation
	var explanation *domain.QuestionContent
	if len(q.Explanation) > 0 {
		var exp domain.QuestionContent
		if err := json.Unmarshal(q.Explanation, &exp); err == nil {
			explanation = &exp
		}
	}

	// Convert options
	options := make([]dto.OptionResponse, len(q.Options))
	for i, opt := range q.Options {
		var optContent domain.QuestionContent
		_ = json.Unmarshal(opt.Content, &optContent)
		options[i] = dto.OptionResponse{
			ID:        opt.ID,
			Content:   optContent,
			IsCorrect: opt.IsCorrect,
		}
	}

	// Convert taxonomies
	taxonomies := make([]dto.TaxonomyResponse, len(q.Taxonomies))
	for i, t := range q.Taxonomies {
		taxonomies[i] = dto.TaxonomyResponse{
			ID:       t.ID,
			Name:     t.Name,
			Type:     t.Type,
			ParentID: t.ParentID,
		}
	}

	return &dto.QuestionResponse{
		ID:           q.ID,
		Title:        q.Title,
		Content:      content,
		QuestionType: q.QuestionType,
		Difficulty:   q.Difficulty,
		Explanation:  explanation,
		Options:      options,
		Taxonomies:   taxonomies,
		CreatedAt:    q.CreatedAt.Format("2006-01-02T15:04:05Z"),
		UpdatedAt:    q.UpdatedAt.Format("2006-01-02T15:04:05Z"),
	}
}
