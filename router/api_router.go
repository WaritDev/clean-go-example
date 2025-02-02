package router

import (
	"github.com/cnc-csku/recruiting-web-backend/configs"
	"github.com/cnc-csku/recruiting-web-backend/internal/adapters/rest"
	"github.com/cnc-csku/recruiting-web-backend/middlewares"

	// "github.com/cnc-csku/recruiting-web-backend/middlewares"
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

	app.Post("/app", handler.NisitInfo.Create)
	app.Get("/app/:ID", handler.ApplicationInfo.FindByApplicationInfoId)
	app.Get("/nisit/:ID", handler.NisitInfo.FindNisitInfoById)
	app.Put("/nisit/:ID", handler.NisitInfo.Edit)

	api.Use(middlewares.JwtMiddleware(cfg.JWTSecret))
	api.Use(middlewares.RbacMiddleware())

	api.Get("/protected", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusOK).JSON(fiber.Map{
			"message": "protected route",
		})
	})

	adminApiRouter(app, handler)
}

func adminApiRouter(app *fiber.App, handler *rest.Handler) {
	api := app.Group("/admin", middlewares.RbacMiddleware())

	api.Get("/protected", func(c *fiber.Ctx) error {
		return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
			"message": "protected route",
		})
	})
}

func QuestionApiRouter(app *fiber.App, handler *rest.Handler) {
	api := app.Group("/questions")

	api.Get("/", handler.Question.GetQuestions)
	api.Get("/:id", handler.Question.GetQuestion)
	api.Post("/", handler.Question.CreateQuestion)
	api.Put("/:id", handler.Question.UpdateQuestion)
	api.Delete("/:id", handler.Question.DeleteQuestion)

}
