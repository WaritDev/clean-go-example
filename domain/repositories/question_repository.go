package repositories

import (
	"context"

	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
	"github.com/cnc-csku/recruiting-web-backend/domain/responses"
)

type QuestionRepository interface {
	CreateQuestion(ctx context.Context, req *requests.CreateQuestionRequest) error
	UpdateQuestion(ctx context.Context, req *requests.EditQuestionRequest) (*responses.QuestionResponse, error)
	FindById(ctx context.Context, id string) (*responses.QuestionResponse, error)
	DeleteById(ctx context.Context, id string) error
	GetQuestions(ctx context.Context, filter *requests.FilterQuestion) ([]responses.QuestionResponse, error)
}
