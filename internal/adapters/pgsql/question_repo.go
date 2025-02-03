package pgsql

import (
	"context"
	"database/sql"
	"fmt"
	"log"

	"github.com/cnc-csku/recruiting-web-backend/domain/repositories"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
	"github.com/cnc-csku/recruiting-web-backend/domain/responses"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type QuestionSQLRepository struct {
	db *sqlx.DB
}

func NewQuestionSQLRepository(db *sqlx.DB) repositories.QuestionRepository {
	return &QuestionSQLRepository{
		db: db,
	}
}

// CreateQuestion implements repositories.QuestionRepository.
func (q *QuestionSQLRepository) CreateQuestion(ctx context.Context, req *requests.CreateQuestionRequest) error {
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}

	_, err = q.db.ExecContext(ctx, "INSERT INTO questions (id, question, expected_ans, question_type, question_difficulty) VALUES ($1, $2, $3, $4, $5)", id.String(), req.Question, req.ExpectedAns, req.QuestionType, req.QuestionDifficulty)

	if err != nil {
		log.Println(err)
	}
	return err

}

// DeleteById implements repositories.QuestionRepository.
func (q *QuestionSQLRepository) DeleteById(ctx context.Context, id string) error {
	result, err := q.db.ExecContext(ctx, "DELETE FROM questions WHERE id=$1", id)
	if err != nil {
		log.Println(err)
		return err
	}
	row, err := result.RowsAffected()
	if row == 0 {
		return sql.ErrNoRows
	}

	if err != nil {
		log.Println(err)
	}

	return err

}

// EditById implements repositories.QuestionRepository.
func (q *QuestionSQLRepository) UpdateQuestion(ctx context.Context, req *requests.EditQuestionRequest) (*responses.QuestionResponse, error) {
	row := q.db.QueryRowContext(ctx, `
	UPDATE questions 
	SET question=$2 , expected_ans=$3 , question_type=$4 , question_difficulty=$5 
	WHERE id=$1 
	RETURNING id , question , expected_ans , question_type , question_difficulty ,  number_of_usage;
	`, req.ID, req.Question, req.ExpectedAns, req.QuestionType, req.QuestionDifficulty)

	res := new(responses.QuestionResponse)
	err := row.Scan(
		&res.ID,
		&res.Question,
		&res.ExpectedAns,
		&res.QuestionType,
		&res.QuestionDifficulty,
		&res.NumberOfUsage,
	)

	if err != nil {
		return nil, err
	}

	return res, nil

}

// FindById implements repositories.QuestionRepository.
func (q *QuestionSQLRepository) FindById(ctx context.Context, id string) (*responses.QuestionResponse, error) {
	res := new(responses.QuestionResponse)
	result := q.db.QueryRowContext(ctx, "SELECT id , question , expected_ans , question_type , question_difficulty ,  number_of_usage FROM questions WHERE id=$1", id)

	err := result.Scan(
		&res.ID,
		&res.Question,
		&res.ExpectedAns,
		&res.QuestionType,
		&res.QuestionDifficulty,
		&res.NumberOfUsage,
	)

	switch err {
	case sql.ErrNoRows:
		return nil, nil
	case nil:
		return res, nil
	default:
		return nil, err
	}
}

func isFirst(count *int) string {
	if *count > 0 {
		return "AND "
	} else if *count == 0 {
		*count++
	}
	return ""
}

// GetQuestions implements repositories.QuestionRepository.
func (q *QuestionSQLRepository) GetQuestions(ctx context.Context, filter *requests.FilterQuestion) ([]responses.QuestionResponse, error) {
	// must implement filter later
	var questions []responses.QuestionResponse
	filterQuery := ""
	if filter != nil {
		count := 0
		filterQuery += " WHERE "
		if filter.Keyword != "" {
			isFirst(&count)
			filterQuery += fmt.Sprintf("question LIKE '%%%s%%'", filter.Keyword)
		}

		if filter.QuestionDifficulty != "" {
			isFirst(&count)
			filterQuery += fmt.Sprintf("question_difficulty = %s", filter.QuestionDifficulty)
		}

		if filter.QuestionType != "" {
			isFirst(&count)
			filterQuery += fmt.Sprintf("question_type = %s", filter.QuestionDifficulty)
		}
		if count == 0 {
			filterQuery = ""
		}

		if filter.SortBy != "" {
			filterQuery += fmt.Sprintf("ORDER BY %s", filter.SortBy)
		}

	}
	rows, err := q.db.QueryContext(ctx, "SELECT id , question , expected_ans , question_type , question_difficulty ,  number_of_usage FROM questions"+filterQuery)

	if err != nil {
		log.Printf("err : %v", err)
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var question responses.QuestionResponse
		err := rows.Scan(
			&question.ID,
			&question.Question,
			&question.ExpectedAns,
			&question.QuestionType,
			&question.QuestionDifficulty,
			&question.NumberOfUsage,
		)
		if err != nil {
			return nil, err
		}

		questions = append(questions, question)
	}

	return questions, nil

}
