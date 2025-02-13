package pgsql

import (
	"context"
	"database/sql"
	"errors"

	"github.com/cnc-csku/recruiting-web-backend/domain/models"
	"github.com/cnc-csku/recruiting-web-backend/domain/repositories"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
)

type UserMySQLRepository struct {
	db *sqlx.DB
}

func NewUserMySQLRepository(db *sqlx.DB) repositories.UserRepository {
	return &UserMySQLRepository{
		db: db,
	}
}

func (u *UserMySQLRepository) Create(ctx context.Context, req *requests.UserRegisterRequest) (*models.User, error) {
	// Generate UUID
	id, err := uuid.NewV7()
	if err != nil {
		return nil, err
	}
	const queryStr = `INSERT INTO users (id, email, name, picture, role, created_at, updated_at) VALUES ($1, $2, $3, $4, 'candidate',CURRENT_TIMESTAMP, CURRENT_TIMESTAMP) 
					  RETURNING id, email, name, picture, role, created_at, updated_at;`

	row := u.db.QueryRowContext(ctx, queryStr, id.String(), req.Email, req.Name, req.Picture)

	var r models.User
	err = row.Scan(&r.ID, &r.Email, &r.Name, &r.Picture, &r.Role, &r.CreatedAt, &r.UpdatedAt)

	return &r, err
}

func (u *UserMySQLRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	err := u.db.GetContext(ctx, &user, `
		SELECT id, email, name, picture, role, created_at, updated_at 
		FROM users 
		WHERE email=$1
	`, email)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, sql.ErrNoRows
	case err == nil:
		return &user, nil
	default:
		return nil, err
	}
}

// FindByUUID implements repositories.UserRepository.
func (u *UserMySQLRepository) FindByUUID(ctx context.Context, id string) (*models.User, error) {
	var user models.User
	err := u.db.GetContext(ctx, &user, `
		SELECT id, email, name, picture, role, created_at, updated_at 
		FROM users 
		WHERE id=$1;
	`, id)

	switch {
	case errors.Is(err, sql.ErrNoRows):
		return nil, sql.ErrNoRows
	case err == nil:
		return &user, nil
	default:
		return nil, err
	}
}
