package pgsql

import (
	"context"
	"github.com/cnc-csku/recruiting-web-backend/domain/models"
	"log"

	"github.com/cnc-csku/recruiting-web-backend/domain/repositories"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type InterviewPGSQLRepository struct {
	db *sqlx.DB
}

func NewInterviewPGSQLRepository(db *sqlx.DB) repositories.InterviewRepository {
	return &InterviewPGSQLRepository{
		db: db,
	}
}

func (i *InterviewPGSQLRepository) CreateInterview(ctx context.Context, req *models.Interview) error {
	// Generate UUID
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}

	execStr := `INSERT INTO public.interviews (
					id, label, start_time, end_time
				) VALUES ($1, $2, $3, $4);`

	_, err = i.db.ExecContext(ctx, execStr, id.String(), req.Label, req.StartTime, req.EndTime)

	if err != nil {
		return err
	}

	return nil
}

func (i *InterviewPGSQLRepository) GetInterviews(ctx context.Context) ([]models.Interview, error) {
	rows, err := i.db.QueryxContext(ctx, "SELECT * FROM public.interviews")

	if err != nil {
		log.Printf("error: %v\n", err)
		return nil, err
	}

	var interviewResponses []models.Interview

	for rows.Next() {
		var interview models.Interview

		err := rows.Scan(
			&interview.ID,
			&interview.Label,
			&interview.StartTime,
			&interview.EndTime,
			&interview.Status,
			&interview.CreatedAt,
			&interview.UpdatedAt,
		)

		if err != nil {
			log.Printf("error: %v\n", err)
			return nil, err
		}

		interviewResponses = append(interviewResponses, interview)
	}

	return interviewResponses, nil
}

func (i *InterviewPGSQLRepository) GetInterview(ctx context.Context, id string) (*models.Interview, error) {
	queryStr := `SELECT * FROM public.interviews WHERE id = $1;`
	row := i.db.QueryRowContext(ctx, queryStr, id)
	var interview models.Interview
	err := row.Scan(
		&interview.ID,
		&interview.Label,
		&interview.StartTime,
		&interview.EndTime,
		&interview.Status,
		&interview.CreatedAt,
		&interview.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}

	return &interview, nil
}

func (i *InterviewPGSQLRepository) ReserveInterview(ctx context.Context, interviewID string, newStatus string) (*models.Interview, error) {
	var execStr = `UPDATE public.interviews SET status = $1 WHERE id = $2 RETURNING *;`
	row := i.db.QueryRowContext(ctx, execStr, newStatus, interviewID)

	var interview models.Interview
	err := row.Scan(
		&interview.ID,
		&interview.Label,
		&interview.StartTime,
		&interview.EndTime,
		&interview.Status,
		&interview.CreatedAt,
		&interview.UpdatedAt,
	)

	if err != nil {
		return nil, err
	}

	return &interview, nil
}

func (i *InterviewPGSQLRepository) UpdateInterview(ctx context.Context, req *models.Interview) (*models.Interview, error) {
	return nil, nil
}
