package pgsql

import (
	"context"
	"database/sql"
	"github.com/cnc-csku/recruiting-web-backend/domain/models"
	"github.com/cnc-csku/recruiting-web-backend/domain/repositories"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
	"log"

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

func (u *UserMySQLRepository) Create(ctx context.Context, req *requests.UserRegisterRequest) error {
	// Generate UUID
	id, err := uuid.NewV7()
	if err != nil {
		return err
	}

	_, err = u.db.QueryContext(ctx, `INSERT INTO users (id, email, name, picture, created_at, updated_at) VALUES ($1, $2, $3, $4, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP)`, id.String(), req.Email, req.Name, req.Picture)

	return err
}

func (u *UserMySQLRepository) FindByEmail(ctx context.Context, email string) (*models.User, error) {
	var user models.User
	err := u.db.GetContext(ctx, &user, `
		SELECT id, email, name, picture, created_at, updated_at 
		FROM users 
		WHERE email=$1
	`, email)
	log.Println("user_repo.FindByEmail")
	if err == sql.ErrNoRows {
		return nil, nil
	}

	if err != nil {
		return nil, err
	}

	return &user, nil
}
