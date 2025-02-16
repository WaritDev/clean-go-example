package pgsql

import (
	"context"
	"database/sql"
	"time"

	"github.com/cnc-csku/recruiting-web-backend/domain/models"
	"github.com/cnc-csku/recruiting-web-backend/domain/repositories"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
	"github.com/cnc-csku/recruiting-web-backend/domain/responses"
	"github.com/gofiber/fiber/v2/log"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type NisitInfoPostgreSQLRepository struct {
	db *sqlx.DB
}

func NewNisitInfoPostgreSQLRepository(db *sqlx.DB) repositories.NisitInfoRepository {
	return &NisitInfoPostgreSQLRepository{
		db: db,
	}
}

func (n *NisitInfoPostgreSQLRepository) Create(ctx context.Context, req *requests.NisitInfoCreateRequest, userId string, appInfoId uuid.UUID) error {
	// Generate UUID
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}

	_, err = n.db.ExecContext(ctx, "INSERT INTO public.nisit_infos (id, user_id, nisit_id, name, lastname, nickname, type_of_dpm, social_contact, phone_number, current_living, image_url, app_info_id, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14);", id.String(), userId, req.NisitId, req.Name, req.Lastname, req.Nickname, req.TypeOfDpm, req.SocialContact, req.PhoneNumber, req.CurrentLiving, req.ImageURL, appInfoId, time.Now(), time.Now())

	return err
}

func (n *NisitInfoPostgreSQLRepository) Update(ctx context.Context, req *requests.NisitInfoEditRequest, id uuid.UUID) error {
	var appId string
	query := `
    UPDATE public.nisit_infos
	SET 
	    nisit_id = COALESCE($2, nisit_id),
	    name = COALESCE($3, name),
	    lastname = COALESCE($4, lastname),
	    nickname = COALESCE($5, nickname),
	    type_of_dpm = COALESCE($6, type_of_dpm),
	    social_contact = COALESCE($7, social_contact),
	    phone_number = COALESCE($8, phone_number),
	    current_living = COALESCE($9, current_living),
	    image_url = CASE WHEN $10 IS NOT NULL THEN $10::TEXT ELSE image_url END,
	    updated_at = $11
	WHERE user_id = $1
	RETURNING app_info_id;
	`

	// Execute the query
	err := n.db.QueryRowContext(ctx, query,
		id.String(),
		req.NisitId,
		req.Name,
		req.Lastname,
		req.Nickname,
		req.TypeOfDpm,
		req.SocialContact,
		req.PhoneNumber,
		req.CurrentLiving,
		req.ImageURL,
		time.Now(),
	).Scan(&appId)

	if err != nil {
		return err
	}

	query = `
      UPDATE application_infos
      SET 
          grade = COALESCE($1 , grade),
          expected = COALESCE($2 , expected),
          why_cnc = COALESCE($3 , why_cnc),
          mbti = COALESCE($4 , mbti),
          clubs = COALESCE($5 , clubs),
          tools = COALESCE($6 , tools),
          projects = COALESCE($7 , projects),
          interests = COALESCE($8 , interests),
          hobbies = COALESCE($9 , hobbies),
          nisit_year_participated = COALESCE($10 , nisit_year_participated),
          transcript_url = CASE WHEN $11 IS NOT NULL THEN $11::TEXT ELSE transcript_url END,
          updated_at = CURRENT_TIMESTAMP
      WHERE id = $12
    `

	_, err = n.db.ExecContext(ctx, query,
		req.Grade,
		req.Expected,
		req.WhyCnc,
		req.MBTI,
		req.Clubs,
		req.Tools,
		req.Projects,
		req.Interests,
		req.Hobbies,
		req.NisitYearParticipated,
		req.TranscriptURL,
		appId,
	)

	return err

}

// FindNisitInfoByUserId implements repositories.NisitInfoRepository.
func (n *NisitInfoPostgreSQLRepository) FindNisitInfoByUserId(ctx context.Context, userID string) (*models.NisitInfo, error) {
	var nisitInfo models.NisitInfo
	err := n.db.GetContext(ctx, &nisitInfo, "SELECT * from nisit_infos WHERE user_id = $1", userID)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &nisitInfo, nil
}

func (n *NisitInfoPostgreSQLRepository) FindNisitInfoById(ctx context.Context, id string) (*models.NisitInfo, error) {
	var nisitInfo models.NisitInfo
	err := n.db.GetContext(ctx, &nisitInfo, "SELECT * from nisit_infos WHERE id = $1", id)

	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &nisitInfo, nil
}

// GetNisitInfos implements repositories.NisitInfoRepository.
func (n *NisitInfoPostgreSQLRepository) GetNisitInfos(ctx context.Context, filter *requests.NisitInfosFilter) ([]responses.NisitInfoWithYearResponse, error) {
	query := `
		SELECT 
			nisit_infos.*, 
			application_infos.nisit_year_participated
		FROM 
			nisit_infos
		JOIN 
			application_infos 
		ON 
			nisit_infos.app_info_id = application_infos.id
	`

	var args []interface{}
	isFirst := true
	if filter != nil {
		conditions := []string{}
		if filter.Keyword != "" {
			isFirst = false
			conditions = append(conditions, "(nisit_infos.name ILIKE $1 OR nisit_infos.lastname ILIKE $1 OR nisit_infos.nickname ILIKE $1)")
			args = append(args, "%"+filter.Keyword+"%")
		}
		if filter.Year != 0 {
			var first string
			if isFirst {
				first = "$1"
			} else {
				first = "$2"
			}
			conditions = append(conditions, "application_infos.nisit_year_participated = "+first)
			args = append(args, filter.Year)
		}
		if len(conditions) > 0 {
			query += " WHERE " + conditions[0]
			for i := 1; i < len(conditions); i++ {
				query += " AND " + conditions[i]
			}
		}
	}

	rows, err := n.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var res []responses.NisitInfoWithYearResponse
	for rows.Next() {
		var row responses.NisitInfoWithYearResponse
		err := rows.Scan(
			&row.ID,
			&row.UserId,
			&row.NisitId,
			&row.Name,
			&row.Lastname,
			&row.Nickname,
			&row.TypeOfDpm,
			&row.SocialContact,
			&row.PhoneNumber,
			&row.CurrentLiving,
			&row.ImageURL,
			&row.ApplicationInfoId,
			&row.CreatedAt,
			&row.UpdatedAt,
			&row.Year,
		)
		if err != nil {
			return nil, err
		}
		res = append(res, row)
	}

	return res, nil
}

// GetNisitForm implements repositories.NisitInfoRepository.
func (n *NisitInfoPostgreSQLRepository) GetNisitForm(ctx context.Context, userId string) (*responses.NisitInfoFormResponse, error) {
	query := `
		SELECT 
			n.id,
			n.nisit_id,
			n.name,
			n.lastname,
			n.nickname,
			n.type_of_dpm,
			n.phone_number,
			n.current_living,
			n.social_contact,
			n.image_url,
			a.grade,
			a.expected,
			a.why_cnc,
			a.mbti,
			a.clubs,
			a.tools,
			a.projects,
			a.interests,
			a.hobbies,
			a.nisit_year_participated,
			a.transcript_url
		FROM 
			nisit_infos n
		JOIN 
			application_infos a ON n.app_info_id = a.id
		WHERE 
			n.user_id = $1
	`
	res := &responses.NisitInfoFormResponse{}
	err := n.db.GetContext(ctx, res, query, userId)
	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return res, nil

}

// GetNisitFormByNisitUuid implements repositories.NisitInfoRepository.
func (n *NisitInfoPostgreSQLRepository) GetNisitFormByNisitUuid(ctx context.Context, id string) (*responses.NisitInfoFormResponse, error) {
	query := `
		SELECT 
			n.id,
			n.nisit_id,
			n.name,
			n.lastname,
			n.nickname,
			n.type_of_dpm,
			n.phone_number,
			n.current_living,
			n.image_url,
			n.social_contact,
			a.grade,
			a.expected,
			a.why_cnc,
			a.mbti,
			a.clubs,
			a.tools,
			a.projects,
			a.interests,
			a.hobbies,
			a.nisit_year_participated,
			a.transcript_url
		FROM 
			nisit_infos n
		JOIN 
			application_infos a ON n.app_info_id = a.id
		WHERE 
			n.id = $1
	`
	log.Debugf("id = %s", id)
	res := &responses.NisitInfoFormResponse{}
	err := n.db.GetContext(ctx, res, query, id)
	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return res, nil
}
