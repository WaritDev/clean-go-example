package usecases

import (
	"context"

	"github.com/cnc-csku/recruiting-web-backend/domain/exceptions"
	"github.com/cnc-csku/recruiting-web-backend/domain/models"
	"github.com/cnc-csku/recruiting-web-backend/domain/repositories"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
	"github.com/cnc-csku/recruiting-web-backend/domain/responses"
)

type QusetionUseCase interface {
	AddQuestion(ctx context.Context, req *requests.CreateQuestionRequest) error
	GetQuestionById(ctx context.Context, id string) (*responses.QuestionResponse, error)
	UpdateQuestion(ctx context.Context, id string, req *requests.EditQuestionRequest) (*responses.QuestionResponse, error)
	DeleteQuestion(ctx context.Context, id string) error
	GetQuestions(ctx context.Context, filter *requests.FilterQuestion) ([]responses.QuestionResponse, error)
}
type questionService struct {
	repo repositories.QuestionRepository
}

func NewQuestionService(repository repositories.QuestionRepository) QusetionUseCase {
	return &questionService{
		repo: repository,
	}
}

// AddQuestion implements QusetionUseCase.
func (q *questionService) AddQuestion(ctx context.Context, req *requests.CreateQuestionRequest) error {
	_, validDifficulty := models.QuestionDifficultyEnum[req.QuestionDifficulty]
	_, validType := models.QuestionTypeEnum[req.QuestionType]

	if !validDifficulty || !validType {
		return exceptions.ErrInvalidEnumType
	}
	return q.repo.CreateQuestion(ctx, req)
}

// DeleteQuestion implements QusetionUseCase.
func (q *questionService) DeleteQuestion(ctx context.Context, id string) error {
	return q.repo.DeleteById(ctx, id)
}

// EditQuestion implements QusetionUseCase.
func (q *questionService) UpdateQuestion(ctx context.Context, id string, req *requests.EditQuestionRequest) (*responses.QuestionResponse, error) {
	_, err := q.repo.FindById(ctx, id)
	if err != nil {
		return nil, err
	}

	req.ID = id

	return q.repo.UpdateQuestion(ctx, req)
}

// GetQuestion implements QusetionUseCase.
func (q *questionService) GetQuestions(ctx context.Context, filter *requests.FilterQuestion) ([]responses.QuestionResponse, error) {
	return q.repo.GetQuestions(ctx, filter)
}

// GetQuestionById implements QusetionUseCase.
func (q *questionService) GetQuestionById(ctx context.Context, id string) (*responses.QuestionResponse, error) {
	return q.repo.FindById(ctx, id)
}
