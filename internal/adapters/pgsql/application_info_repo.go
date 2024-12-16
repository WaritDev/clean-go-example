package pgsql

import (
	"context"
	"database/sql"
	"time"

	"github.com/cnc-csku/recruiting-web-backend/domain/models"
	"github.com/cnc-csku/recruiting-web-backend/domain/repositories"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type ApplicationInfoPostgreSQLRepository struct {
	db *sqlx.DB
}

func NewApplicationInfoMySQLRepository (db *sqlx.DB) repositories.ApplicationInfoRepository{
	return &ApplicationInfoPostgreSQLRepository{
		db : db,
	}
}

func (a *ApplicationInfoPostgreSQLRepository) Create(ctx context.Context, req *requests.NisitInfoCreateRequest) (uuid.UUID, error) {
	//Generate UUID
	id, err := uuid.NewV7()
	if err != nil {
		return uuid.Nil, err
	}

	_, err = a.db.QueryContext(ctx, "INSERT INTO public.application_infos (id, grade, expected, why_cnc, mbti, clubs, tools, projects, interests, hobbies, nisit_year_participated, transcript_url, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)",id.String(), req.Grade, req.Expected, req.WhyCnc, req.MBTI, req.Clubs, req.Tools, req.Projects, req.Interests, req.Hobbies, req.NisitYearParticipated, req.TranscriptURL, time.Now())
	
	return id, err
}

func (a *ApplicationInfoPostgreSQLRepository) FindByApplicationInfoId(ctx context.Context, id string) (*models.ApplicationInfo, error) {
	var applicationInfo models.ApplicationInfo
	err := a.db.GetContext(ctx, &applicationInfo, "SELECT * FROM application_infos WHERE id = $1", id)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &applicationInfo, nil
}