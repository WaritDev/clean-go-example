package router

import (
	"github.com/cnc-csku/recruiting-web-backend/configs"
	"github.com/cnc-csku/recruiting-web-backend/internal/adapters/rest"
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

	api.Get("/test", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"success": true,
			"test":    "I want to be ninja",
		})
	})

	app.Post("/register", handler.User.Register)
	app.Post("/login", handler.User.Login)

	// api.Use(middlewares.JwtMiddleware(cfg.JWTSecret))

	api.Get("/protected", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "protected route",
		})
	})

	// User
	//api.Post("/users", handler.User.CreateUser)
}

func QuestionApiRouter(app *fiber.App, handler *rest.Handler) {
	api := app.Group("/questions")

	api.Get("/", handler.Question.GetQuestions)
	api.Get("/:id", handler.Question.GetQuestion)
	api.Post("/", handler.Question.CreateQuestion)
	api.Put("/:id", handler.Question.UpdateQuestion)
	api.Delete("/:id", handler.Question.DeleteQuestion)

}
