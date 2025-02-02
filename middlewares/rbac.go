package middlewares

import (
	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
	"regexp"
)

func RbacMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// Extract the JWT claims
		user := c.Locals("user").(*jwt.Token)

		claims := user.Claims.(jwt.MapClaims)

		// Extract user role from claims
		role, ok := claims["role"].(string)
		if !ok {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"message": "Missing role",
			})
		}

		// Role-based route access
		path := c.Path()

		if isMatch, err := regexp.MatchString("/admin/.*", path); err == nil && isMatch {
			if role != "admin" {
				return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
					"message": "Invalid role",
				})
			}
		}

		return c.Next()
	}
}

func matchPath(path string, regxString string) (bool, error) {
	regx, err := regexp.Compile(regxString)
	if err != nil {
		return false, fiber.NewError(fiber.StatusInternalServerError, err.Error())
	}

	return regx.MatchString(path), nil
}
