package utils

import (
	"github.com/cnc-csku/recruiting-web-backend/domain/exceptions"
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func GetUserIDFromJWT(c *fiber.Ctx) (string, error) {
	// Find id from jwt
	user, ok := c.Locals("user").(*jwt.Token)
	if !ok {
		return "", exceptions.ErrTokenNotFound
	}
	claims, ok := user.Claims.(jwt.MapClaims)
	if !ok {
		return "", exceptions.ErrTokenNotFound
	}
	userId, ok := claims["id"].(string)
	if !ok {
		return "", exceptions.ErrTokenNotFound
	}

	return userId, nil
}
