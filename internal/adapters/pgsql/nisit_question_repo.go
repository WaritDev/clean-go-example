package pgsql

import (
	"context"

	"github.com/cnc-csku/recruiting-web-backend/domain/exceptions"
	"github.com/cnc-csku/recruiting-web-backend/domain/repositories"
	"github.com/cnc-csku/recruiting-web-backend/domain/responses"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type NisitQuestionSQLRepository struct {
	db *sqlx.DB
}

func NewNisitQuestionSQLRepository(db *sqlx.DB) repositories.NisitQuestionRepository {
	return &NisitQuestionSQLRepository{
		db: db,
	}
}

// FindById implements repositories.NisitQuestionRepository.
// AddQuestionToNisit implements repositories.NisitQuestionRepository.

func (n *NisitQuestionSQLRepository) AddQuestionToNisit(ctx context.Context, nisitId string, questionId string) error {
	if nisitId == "" || questionId == "" {
		return exceptions.ErrFieldRequired
	}

	id, err := uuid.NewV7()
	if err != nil {
		return err
	}

	_, err = n.db.ExecContext(ctx, "INSERT INTO nisit_questions (id , nisit_id , question_id) VALUES ($1 , $2 , $3)", id.String(), nisitId, questionId)

	if err != nil {
		return err
	}

	return nil
}

// GiveCommentToNisit implements repositories.NisitQuestionRepository.
func (n *NisitQuestionSQLRepository) GiveCommentToNisit(ctx context.Context, nisitId string, questionId string, comment string) error {
	query := `UPDATE nisit_questions SET comment=$1 WHERE nisit_id = $2 AND question_id = $3`

	result, err := n.db.ExecContext(ctx, query, comment, nisitId, questionId)
	if err != nil {
		return err
	}

	row, err := result.RowsAffected()

	if err != nil {
		return err
	}

	if row == 0 {
		return exceptions.ErrNoQuestionFoundInThisNisit
	}

	return nil
}

// GiveScoreToNisit implements repositories.NisitQuestionRepository.
func (n *NisitQuestionSQLRepository) GiveScoreToNisit(ctx context.Context, nisitId string, questionId string, score int) error {
	query := `UPDATE nisit_questions SET score=$1 WHERE nisit_id = $2 AND question_id = $3`

	result, err := n.db.ExecContext(ctx, query, score, nisitId, questionId)
	if err != nil {
		return err
	}

	row, err := result.RowsAffected()

	if err != nil {
		return err
	}

	if row == 0 {
		return exceptions.ErrNoQuestionFoundInThisNisit
	}

	return nil
}

func (n *NisitQuestionSQLRepository) CheckExistingNisitQuestion(ctx context.Context, nisitId string, questionId string) (bool, error) {
	query := `
	SELECT EXISTS (
			SELECT 1
			FROM nisit_questions
			WHERE nisit_id = $1 AND question_id = $2
		);
	`

	var exist bool
	err := n.db.GetContext(ctx, &exist, query, nisitId, questionId)
	if err != nil {
		return false, err
	}

	return exist, nil
}

// GetQuestionsByNisitId implements repositories.NisitQuestionRepository.
func (n *NisitQuestionSQLRepository) GetQuestionsByNisitId(ctx context.Context, nisitId string) ([]responses.NisitQuestionResponse, error) {
	query := `
	SELECT 
		q.id, q.question, q.question_type, q.expected_ans, q.question_difficulty, 
		n.score, n.comment
	FROM 
		nisit_questions n
	JOIN 
		questions q ON n.question_id = q.id
	WHERE 
		n.nisit_id = $1;
	`

	var nisitQuestions []responses.NisitQuestionResponse

	// Use SelectContext with proper struct tags
	err := n.db.SelectContext(ctx, &nisitQuestions, query, nisitId)
	if err != nil {
		return nil, err
	}

	return nisitQuestions, nil
}

// RemoveQuestionFromNisit implements repositories.NisitQuestionRepository.
func (n *NisitQuestionSQLRepository) RemoveQuestionFromNisit(ctx context.Context, nisitId string, questionId string) error {
	exist, err := n.CheckExistingNisitQuestion(ctx, nisitId, questionId)
	if err != nil {
		return nil
	}

	if !exist {
		return exceptions.ErrNoQuestionFoundInThisNisit
	}
	query := `DELETE FROM nisit_questions WHERE question_id = $1 AND nisit_id = $2`
	_, err = n.db.ExecContext(ctx, query, questionId, nisitId)

	return err

}
