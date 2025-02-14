package pgsql

import (
	"context"
	"database/sql"
	"errors"

	"github.com/cnc-csku/recruiting-web-backend/domain/models"
	"github.com/cnc-csku/recruiting-web-backend/domain/repositories"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type InterviewPaticipantsDB struct {
	db *sqlx.DB
}

func NewInterviewParticipantsDB(db *sqlx.DB) repositories.InterviewParticipantsRepository {
	return &InterviewPaticipantsDB{
		db: db,
	}
}

// GetInterviewTimes implements repositories.InterviewParticipantsRepository.
func (i *InterviewPaticipantsDB) GetInterviewTimes(ctx context.Context) ([]models.InterviewParticipant, error) {
	query := `
	SELECT
		id,
		user_id,
		interview_id,
		created_at,
		updated_at
	FROM
		public.interviews_participants;
	`
	rows, err := i.db.QueryContext(ctx, query)
	if err != nil {
		return nil, err
	}

	var interviews []models.InterviewParticipant
	for rows.Next() {
		var interview models.InterviewParticipant
		err = rows.Scan(
			&interview.ID,
			&interview.UserID,
			&interview.InterviewID,
			&interview.CreatedAt,
			&interview.UpdateAt,
		)
		if err != nil {
			return nil, err
		}
		interviews = append(interviews, interview)
	}

	return interviews, nil

}

// GetParticipantsInterviewTimeByID implements repositories.InterviewParticipantsRepository.
func (i *InterviewPaticipantsDB) GetParticipantsInterviewTimeByID(ctx context.Context, id string) (*models.InterviewParticipant, error) {
	query := `
	SELECT
		id,
		user_id,
		interview_id,
		created_at,
		updated_at
	FROM
		public.interviews_participants
	WHERE
		user_id = $1;
	`
	var interview models.InterviewParticipant
	err := i.db.QueryRowContext(ctx, query, id).Scan(
		&interview.ID,
		&interview.UserID,
		&interview.InterviewID,
		&interview.CreatedAt,
		&interview.UpdateAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	return &interview, nil
}

// Reserve implements repositories.InterviewParticipantsRepository.
func (i *InterviewPaticipantsDB) Reserve(ctx context.Context, userID string, interviewID string) error {
	query := `
		INSERT INTO public.interviews_participants (
			id,
			user_id,
			interview_id
		) VALUES ($1, $2, $3);
	`
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}
	_, err = i.db.ExecContext(ctx, query, id.String(), userID, interviewID)
	return err
}

// Unreserve implements repositories.InterviewParticipantsRepository.
func (i *InterviewPaticipantsDB) Unreserve(ctx context.Context, userID string, interviewID string) error {
	query := `
		DELETE FROM public.interviews_participants WHERE user_id = $1 AND interview_id = $2
	`
	_, err := i.db.ExecContext(ctx, query, userID, interviewID)
	return err
}
