package repositories

import (
	"context"

	"github.com/cnc-csku/recruiting-web-backend/domain/responses"
)

type NisitQuestionRepository interface {
	AddQuestionToNisit(ctx context.Context, nisitId string, questionId string) error
	RemoveQuestionFromNisit(ctx context.Context, nisitId string, questionId string) error
	GiveScoreToNisit(ctx context.Context, nisitId string, questionId string, score int) error
	GiveCommentToNisit(ctx context.Context, nisitId string, questionId string, comment string) error
	GetQuestionsByNisitId(ctx context.Context, nisitId string) ([]responses.NisitQuestionResponse, error)
	CheckExistingNisitQuestion(ctx context.Context, nisitId string, questionId string) (bool, error)
}
