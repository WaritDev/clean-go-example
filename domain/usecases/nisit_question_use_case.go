package usecases

import (
	"context"

	"github.com/cnc-csku/recruiting-web-backend/domain/exceptions"
	"github.com/cnc-csku/recruiting-web-backend/domain/repositories"
	"github.com/cnc-csku/recruiting-web-backend/domain/responses"
)

type NisitQuestionUseCase interface {
	AssignQuestion(ctx context.Context, nisit_id string, question_id string) error
	UnAssignQuestion(ctx context.Context, nisit_id string, question_id string) error
	AssignComment(ctx context.Context, nisit_id string, question_id string, comment string) error
	AssignScore(ctx context.Context, nisit_id string, question_id string, score int) error
	GetAssignedQuestion(ctx context.Context, nisit_id string) ([]responses.NisitQuestionResponse, error)
}

type nisitQuestionService struct {
	nisitRepo         repositories.NisitInfoRepository
	questionRepo      repositories.QuestionRepository
	nisitQuestionRepo repositories.NisitQuestionRepository
}

func NewNisitQuestionServide(nisitQuestionRepo repositories.NisitQuestionRepository, questionRepo repositories.QuestionRepository, nisitRepo repositories.NisitInfoRepository) NisitQuestionUseCase {
	return &nisitQuestionService{
		nisitRepo:         nisitRepo,
		questionRepo:      questionRepo,
		nisitQuestionRepo: nisitQuestionRepo,
	}
}

// AssignComment implements NisitQuestionUseCase.
func (n *nisitQuestionService) AssignComment(ctx context.Context, nisit_id string, question_id string, comment string) error {
	if nisit_id == "" || question_id == "" || comment == "" {
		return exceptions.ErrInputInvalid
	}
	nisit, err := n.nisitRepo.FindNisitInfoById(ctx, nisit_id)
	if err != nil {
		return err
	}
	if nisit == nil {
		return exceptions.ErrNisitInfoNotFound
	}

	question, err := n.questionRepo.FindById(ctx, question_id)
	if err != nil {
		return err
	}

	if question == nil {
		return exceptions.ErrQuestionNotFound
	}

	return n.nisitQuestionRepo.GiveCommentToNisit(ctx, nisit_id, question_id, comment)
}

// AssignQuestion implements NisitQuestionUseCase.
func (n *nisitQuestionService) AssignQuestion(ctx context.Context, nisit_id string, question_id string) error {
	if nisit_id == "" || question_id == "" {
		return exceptions.ErrInputInvalid
	}
	nisit, err := n.nisitRepo.FindNisitInfoById(ctx, nisit_id)
	if err != nil {
		return err
	}
	if nisit == nil {
		return exceptions.ErrNisitInfoNotFound
	}

	question, err := n.questionRepo.FindById(ctx, question_id)
	if err != nil {
		return err
	}

	if question == nil {
		return exceptions.ErrQuestionNotFound
	}

	exist , err := n.nisitQuestionRepo.CheckExistingNisitQuestion(ctx , nisit_id , question_id)
	if err != nil {
		return err
	}

	if exist {
		return exceptions.ErrQuestionAlreadyAssign
	}
	


	return n.nisitQuestionRepo.AddQuestionToNisit(ctx, nisit_id, question_id)
}

// AssignScore implements NisitQuestionUseCase.
func (n *nisitQuestionService) AssignScore(ctx context.Context, nisit_id string, question_id string, score int) error {
	if nisit_id == "" || question_id == "" {
		return exceptions.ErrInputInvalid
	}
	nisit, err := n.nisitRepo.FindNisitInfoById(ctx, nisit_id)
	if err != nil {
		return err
	}
	if nisit == nil {
		return exceptions.ErrNisitInfoNotFound
	}

	question, err := n.questionRepo.FindById(ctx, question_id)
	if err != nil {
		return err
	}

	if question == nil {
		return exceptions.ErrQuestionNotFound
	}

	if score < 0 || score > 5 {
		return exceptions.ErrScoreInvalid
	}
	return n.nisitQuestionRepo.GiveScoreToNisit(ctx, nisit_id, question_id, score)
}

// GetAssignedQuestion implements NisitQuestionUseCase.
func (n *nisitQuestionService) GetAssignedQuestion(ctx context.Context, nisit_id string) ([]responses.NisitQuestionResponse, error) {
	if nisit_id == "" {
		return nil, exceptions.ErrInputInvalid
	}

	nisit, err := n.nisitRepo.FindNisitInfoById(ctx, nisit_id)

	if nisit == nil {
		return nil, exceptions.ErrNisitInfoNotFound
	}

	if err != nil {
		return nil, err
	}

	return n.nisitQuestionRepo.GetQuestionsByNisitId(ctx, nisit_id)

}

// UnAssignQuestion implements NisitQuestionUseCase.
func (n *nisitQuestionService) UnAssignQuestion(ctx context.Context, nisit_id string, question_id string) error {
	if nisit_id == "" || question_id == "" {
		return exceptions.ErrInputInvalid
	}
	nisit, err := n.nisitRepo.FindNisitInfoById(ctx, nisit_id)
	if err != nil {
		return err
	}
	if nisit == nil {
		return exceptions.ErrNisitInfoNotFound
	}

	question, err := n.questionRepo.FindById(ctx, question_id)
	if err != nil {
		return err
	}

	if question == nil {
		return exceptions.ErrQuestionNotFound
	}

	return n.nisitQuestionRepo.RemoveQuestionFromNisit(ctx, nisit_id, question_id)
}
