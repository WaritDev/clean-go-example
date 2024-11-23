package router

import (
	"github.com/cnc-csku/recruiting-web-backend/configs"
	"github.com/cnc-csku/recruiting-web-backend/internal/adapters/rest"
	"github.com/cnc-csku/recruiting-web-backend/middlewares"
	"github.com/gofiber/fiber/v2"
)

func RegisterApiRputer(app *fiber.App, handler *rest.Handler, cfg *configs.Config) {
	api := app.Group("/")

	// Health check
	api.Get("/", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"success": true,
		})
	})

	app.Post("/register", handler.User.Register)
	app.Post("/login", handler.User.Login)

	api.Use(middlewares.JwtMiddleware(cfg.JWTSecret))

	api.Get("/protected", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "protected route",
		})
	})

	// User
	//api.Post("/users", handler.User.CreateUser)
}
