package pgsql

import (
	"context"
	"database/sql"
	"errors"
	"github.com/cnc-csku/recruiting-web-backend/domain/models"
	"github.com/cnc-csku/recruiting-web-backend/domain/repositories"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
	"github.com/gofiber/fiber/v2/log"
	"github.com/jmoiron/sqlx"
)

type SchedulePGSQLRepository struct {
	db *sqlx.DB
}

func NewSchedulePGSQLRepository(db *sqlx.DB) repositories.ScheduleRepository {
	return &SchedulePGSQLRepository{
		db: db,
	}
}

func (s *SchedulePGSQLRepository) GetCurrent(ctx context.Context) (*models.Schedule, error) {
	strQuery := `SELECT * FROM public.schedules WHERE status = 'ongoing' ORDER BY time DESC LIMIT 1;`

	row := s.db.QueryRowxContext(ctx, strQuery)

	var schedule models.Schedule
	err := row.Scan(
		&schedule.ID,
		&schedule.Title,
		&schedule.Time,
		&schedule.Status,
		&schedule.CreatedAt,
		&schedule.UpdatedAt,
	)

	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			strQuery = `SELECT * FROM public.schedules WHERE status = 'complete' ORDER BY time DESC LIMIT 1;`

			row = s.db.QueryRowxContext(ctx, strQuery)

			var schedule models.Schedule
			err = row.Scan(
				&schedule.ID,
				&schedule.Title,
				&schedule.Time,
				&schedule.Status,
				&schedule.CreatedAt,
				&schedule.UpdatedAt,
			)

			return &schedule, err
		}
		return nil, err
	}

	return &schedule, nil
}

func (s *SchedulePGSQLRepository) CompleteCurrent(ctx context.Context, scheduleID int) error {
	strExec := `UPDATE public.schedules SET status = 'complete' WHERE id = $1;`

	_, err := s.db.ExecContext(ctx, strExec, scheduleID)
	if err != nil {
		return err
	}
	return nil
}

func (s *SchedulePGSQLRepository) BeginSchedule(ctx context.Context, scheduleID int) (*models.Schedule, error) {
	strExec := `UPDATE public.schedules SET status = 'ongoing' 
				WHERE id = $1 AND status = 'scheduled' RETURNING *;`

	row := s.db.QueryRowContext(ctx, strExec, scheduleID)

	var schedule models.Schedule
	err := row.Scan(
		&schedule.ID,
		&schedule.Title,
		&schedule.Time,
		&schedule.Status,
		&schedule.CreatedAt,
		&schedule.UpdatedAt,
	)

	if err != nil {
		log.Error(err.Error() + string(rune(scheduleID)))
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &schedule, nil
}

func (s *SchedulePGSQLRepository) Insert(ctx context.Context, req requests.ScheduleCreateRequest) error {
	cmd := "INSERT INTO public.schedules (title, time) VALUES ($1, $2)"

	_, err := s.db.ExecContext(ctx, cmd, req.Title, req.Time)
	if err != nil {
		return err
	}

	return nil
}
