package usecases

import (
	"context"
	"database/sql"
	"errors"

	"github.com/cnc-csku/recruiting-web-backend/configs"
	"github.com/cnc-csku/recruiting-web-backend/domain/exceptions"
	"github.com/cnc-csku/recruiting-web-backend/domain/models"
	"github.com/cnc-csku/recruiting-web-backend/domain/repositories"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
)

type UserUseCase interface {
	Register(ctx context.Context, req *requests.UserRegisterRequest) (*models.User, error)
	GetUser(ctx context.Context, id string) (*models.User, error)
}

type userService struct {
	userRepo repositories.UserRepository
	config   *configs.Config
}

func NewUserService(userRepo repositories.UserRepository, config *configs.Config) UserUseCase {
	return &userService{
		userRepo: userRepo,
		config:   config,
	}
}

func (u *userService) Register(ctx context.Context, req *requests.UserRegisterRequest) (*models.User, error) {
	// Find user by email
	user, err := u.userRepo.FindByEmail(ctx, req.Email)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}

	// Check if user already exist
	if user != nil {
		return nil, exceptions.ErrDuplicatedEmail
	}

	return u.userRepo.Create(ctx, req)
}

// GetUser implements UserUseCase.
func (u *userService) GetUser(ctx context.Context, id string) (*models.User, error) {
	user, err := u.userRepo.FindByUUID(ctx, id)
	if err != nil {
		return nil, err
	}

	return user, err
}
