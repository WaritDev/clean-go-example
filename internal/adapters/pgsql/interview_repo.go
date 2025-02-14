package pgsql

import (
	"context"
	"log"

	"github.com/cnc-csku/recruiting-web-backend/domain/exceptions"
	"github.com/cnc-csku/recruiting-web-backend/domain/models"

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
	rows, err := i.db.QueryxContext(ctx, "SELECT id , label , start_time , end_time , status , count , max_count , created_at , updated_at FROM public.interviews")

	if err != nil {
		log.Printf("error: %v\n", err)
		return nil, err
	}

	var interviews []models.Interview

	for rows.Next() {
		var interview models.Interview

		err := rows.Scan(&interview.ID, &interview.Label, &interview.StartTime, &interview.EndTime, &interview.Status, &interview.Count, &interview.MaxCount, &interview.CreatedAt, &interview.UpdatedAt)

		if err != nil {
			log.Printf("error: %v\n", err)
			return nil, err
		}
		log.Printf("Scanned interview: %+v", interview)

		interviews = append(interviews, interview)
	}

	return interviews, nil
}

func (i *InterviewPGSQLRepository) GetInterview(ctx context.Context, id string) (*models.Interview, error) {
	queryStr := `SELECT id , label , start_time , end_time , status , count , max_count , created_at , updated_at   FROM public.interviews WHERE id = $1;`
	row := i.db.QueryRowContext(ctx, queryStr, id)
	var interview models.Interview
	err := row.Scan(&interview.ID, &interview.Label, &interview.StartTime, &interview.EndTime, &interview.Status, &interview.Count, &interview.MaxCount, &interview.CreatedAt, &interview.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return &interview, nil
}

func (i *InterviewPGSQLRepository) ReserveInterview(ctx context.Context, interviewID string) (*models.Interview, error) {
	var count, maxCount int
	var execStr string

	err := i.db.QueryRowContext(ctx, `SELECT count, max_count FROM public.interviews WHERE id = $1`, interviewID).Scan(&count, &maxCount)
	if err != nil {
		return nil, err
	}
	if count+1 < maxCount {
		execStr = `UPDATE public.interviews SET count = count + 1 WHERE id = $1 RETURNING *;`
	} else if count+1 == maxCount {
		execStr = `UPDATE public.interviews SET status = 'reserved' , count  = count + 1 WHERE id = $1 RETURNING *;`
	}
	row := i.db.QueryRowContext(ctx, execStr, interviewID)

	var interview models.Interview
	err = row.Scan(
		&interview.ID,
		&interview.Label,
		&interview.StartTime,
		&interview.EndTime,
		&interview.CreatedAt,
		&interview.UpdatedAt,
		&interview.Status,
		&interview.Count,
		&interview.MaxCount,
	)

	if err != nil {
		return nil, err
	}

	return &interview, nil
}

func (i *InterviewPGSQLRepository) UpdateInterview(ctx context.Context, req *models.Interview) (*models.Interview, error) {
	return nil, nil
}

// UnreserveInterview implements repositories.InterviewRepository.
func (i *InterviewPGSQLRepository) UnreserveInterview(ctx context.Context, interviewID string) (*models.Interview, error) {
	var count, maxCount int
	var execStr string

	err := i.db.QueryRowContext(ctx, `SELECT count, max_count FROM public.interviews WHERE id = $1`, interviewID).Scan(&count, &maxCount)
	if err != nil {
		return nil, err
	}
	if count-1 >= 0 {
		execStr = `UPDATE public.interviews SET count = count - 1 , status = 'unreserved' WHERE id = $1 RETURNING *;`
	} else {
		return nil, exceptions.ErrInvalidInterview
	}
	row := i.db.QueryRowContext(ctx, execStr, interviewID)

	var interview models.Interview
	err = row.Scan(
		&interview.ID,
		&interview.Label,
		&interview.StartTime,
		&interview.EndTime,
		&interview.CreatedAt,
		&interview.UpdatedAt,
		&interview.Status,
		&interview.Count,
		&interview.MaxCount,
	)

	if err != nil {
		return nil, err
	}

	return &interview, nil
}

// EndInterview implements repositories.InterviewRepository.
func (i *InterviewPGSQLRepository) EndInterview(ctx context.Context, interviewID string) (*models.Interview, error) {
	query := `UPDATE public.interviews SET status = 'completed' WHERE id = $1 `
	row := i.db.QueryRowContext(ctx, query, interviewID)
	var interview models.Interview
	err := row.Scan(
		&interview.ID,
		&interview.Label,
		&interview.StartTime,
		&interview.EndTime,
		&interview.CreatedAt,
		&interview.UpdatedAt,
		&interview.Status,
		&interview.Count,
		&interview.MaxCount,
	)

	if err != nil {
		return nil, err
	}

	return &interview, nil
}
