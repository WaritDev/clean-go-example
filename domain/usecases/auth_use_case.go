package usecases

import (
	"context"
	"encoding/json"
	"github.com/cnc-csku/recruiting-web-backend/configs"
	"github.com/cnc-csku/recruiting-web-backend/domain/exceptions"
	"github.com/cnc-csku/recruiting-web-backend/domain/models"
	"github.com/cnc-csku/recruiting-web-backend/domain/repositories"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
	"github.com/cnc-csku/recruiting-web-backend/domain/responses"
	"github.com/cnc-csku/recruiting-web-backend/internal/infrastructure/auth"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/log"
	"github.com/golang-jwt/jwt"
	"time"
)

type AuthUseCase interface {
	Login(ctx context.Context, req *requests.AuthLoginRequest) (*responses.AuthResponse, error)
	GoogleSignIn() string
	GoogleCallback(ctx *fiber.Ctx) (*responses.AuthResponse, error)
}

type authService struct {
	config   *configs.Config
	userRepo repositories.UserRepository
}

func NewAuthService(config *configs.Config, userReop repositories.UserRepository) AuthUseCase {
	return &authService{
		config:   config,
		userRepo: userReop,
	}
}

func (a *authService) Login(ctx context.Context, req *requests.AuthLoginRequest) (*responses.AuthResponse, error) {
	// Find user by email
	user, err := a.userRepo.FindByEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}

	// Check if user exist
	if user == nil {
		return nil, exceptions.ErrLoginFailed
	}

	// Generate JWT token
	accessToken, err := a.genJWTAccessToken(user)
	if err != nil {
		return nil, err
	}

	return &responses.AuthResponse{
		Email:       user.Email,
		Name:        user.Name,
		AccessToken: accessToken,
	}, nil
}

func (a *authService) GoogleSignIn() string {
	url := auth.GoogleOauthConfig.AuthCodeURL(auth.GoogleOauthState)
	return url
}

func (a *authService) GoogleCallback(ctx *fiber.Ctx) (*responses.AuthResponse, error) {
	state := ctx.Query("state")
	if state != auth.GoogleOauthState {
		log.Error("invalid state")
		return nil, exceptions.ErrGoogleAuth
	}

	code := ctx.Query("code")
	token, err := auth.GoogleOauthConfig.Exchange(ctx.Context(), code)
	if err != nil {
		log.Error(err)
		return nil, exceptions.ErrGoogleAuth
	}

	// Fetch user info
	client := auth.GoogleOauthConfig.Client(ctx.Context(), token)
	resp, err := client.Get(a.config.GoogleUserInfo + token.AccessToken)
	if err != nil {
		log.Error(err)
		return nil, exceptions.ErrGoogleAuth
	}
	defer resp.Body.Close()

	var userInfo map[string]interface{}
	if err = json.NewDecoder(resp.Body).Decode(&userInfo); err != nil {
		log.Error(err)
		return nil, exceptions.ErrDecodeUserInfo
	}

	// new a not exist user
	user, err := a.userRepo.FindByEmail(ctx.Context(), userInfo["email"].(string))

	if err != nil && user == nil {
		newUser := &requests.UserRegisterRequest{
			Email:   userInfo["email"].(string),
			Name:    userInfo["name"].(string),
			Picture: userInfo["picture"].(string),
		}

		user, err = a.userRepo.Create(ctx.Context(), newUser)
		if err != nil {
			log.Error(err)
			return nil, err
		}
	} else if err != nil {
		log.Error(err)
		return nil, err
	}

	// generate JWT
	accessToken, err := a.genJWTAccessToken(user)
	if err != nil {
		return nil, err
	}

	return &responses.AuthResponse{
		Email:       user.Email,
		Name:        user.Name,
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
