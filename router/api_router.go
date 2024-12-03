package router

import (
	"github.com/cnc-csku/recruiting-web-backend/configs"
	"github.com/cnc-csku/recruiting-web-backend/internal/adapters/rest"
	"github.com/cnc-csku/recruiting-web-backend/middlewares"
	"github.com/gofiber/fiber/v2"
)

func RegisterApiRouter(app *fiber.App, handler *rest.Handler, cfg *configs.Config) {
	api := app.Group("/")

	// Health check
	api.Get("/", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"success": true,
		})
	})

	api.Post("/register", handler.User.Register)

	gAuth := api.Group("/auth/google")
	gAuth.Get("/", handler.Auth.GoogleSignIn)
	gAuth.Get("/callback", handler.Auth.Callback)

	api.Use(middlewares.JwtMiddleware(cfg.JWTSecret))

	api.Get("/protected", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "protected route",
		})
	})

	api.Post("/protected", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "protected route",
		})
	})

	// User
	//api.Post("/users", handler.User.CreateUser)
}
