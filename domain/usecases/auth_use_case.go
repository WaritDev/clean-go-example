package usecases

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/cnc-csku/recruiting-web-backend/configs"
	"github.com/cnc-csku/recruiting-web-backend/domain/models"
	"github.com/cnc-csku/recruiting-web-backend/domain/repositories"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
	"github.com/cnc-csku/recruiting-web-backend/domain/responses"
	"github.com/gofiber/fiber/v2/log"
	"github.com/golang-jwt/jwt"
	"google.golang.org/api/idtoken"
)

type AuthUseCase interface {
	SignIn(ctx context.Context, req *requests.AuthValidation) (*responses.AuthResponse, error)
}

type authService struct {
	config   *configs.Config
	userRepo repositories.UserRepository
}

func NewAuthService(config *configs.Config, userRepo repositories.UserRepository) AuthUseCase {
	return &authService{
		config:   config,
		userRepo: userRepo,
	}
}

func (a *authService) SignIn(ctx context.Context, req *requests.AuthValidation) (*responses.AuthResponse, error) {
	payload, err := idtoken.Validate(ctx, req.IdToken, a.config.GoogleClientID)
	if err != nil {
		return nil, err
	}

	email, _ := payload.Claims["email"].(string)
	// Find user by email
	user, err := a.userRepo.FindByEmail(ctx, email)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	// Check if user exist
	if user == nil {
		req := &requests.UserRegisterRequest{
			Email:   payload.Claims["email"].(string),
			Name:    payload.Claims["name"].(string),
			Picture: payload.Claims["picture"].(string),
		}
		log.Debugf("User registration request: %+v", req)
		user, err = a.userRepo.Create(ctx, req)
		if err != nil {
			return nil, err
		}
	}

	// Generate JWT token
	accessToken, err := a.genJWTAccessToken(user)
	if err != nil {
		return nil, err
	}

	return &responses.AuthResponse{
		Email:       user.Email,
		Name:        user.Name,
		Role:        user.Role,
		AccessToken: accessToken,
	}, nil
}

func (a *authService) genJWTAccessToken(user *models.User) (string, error) {
	expiration, err := time.ParseDuration(a.config.JWTExpiration)
	if err != nil {
		return "", err
	}

	expireAt := time.Now().Add(expiration)

	claims := jwt.MapClaims{
		"id":    user.ID,
		"name":  user.Name,
		"email": user.Email,
		"role":  user.Role,
		"exp":   expireAt.Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	// Sign the token with the secret
	tokenString, err := token.SignedString([]byte(a.config.JWTSecret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
