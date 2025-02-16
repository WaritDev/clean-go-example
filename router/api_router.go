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

	app.Get("/countdown", handler.Schedule.GetCurrent)

	api.Use(middlewares.JwtMiddleware(cfg.JWTSecret))
	api.Use(middlewares.RbacMiddleware())

	app.Post("/upload", handler.NisitInfo.UploadFile)

	// app.Get("/user", handler.User.GetUser)
	app.Get("/app/:ID", handler.ApplicationInfo.FindByApplicationInfoId)

	app.Get("/nisit/:ID", handler.NisitInfo.FindNisitInfoById)
	app.Put("/nisit/", handler.NisitInfo.Edit)

	app.Post("/nisit/", handler.NisitInfo.GetNisits)

	app.Post("/app", handler.NisitInfo.Create)
	// get Form data
	app.Get("/nisit", handler.NisitInfo.GetNisitForm)
	app.Get("/nisit/id/:ID", handler.NisitInfo.GetNistiFormById)

	adminApiRouter(app, handler)
}

func adminApiRouter(app *fiber.App, handler *rest.Handler) {
	api := app.Group("/admin", middlewares.RbacMiddleware())

	// Interview Participants
	api.Get("/participants", handler.InterviewParticipant.GetInterviewParticipants)
	// Interview
	api.Post("/interview", handler.Interview.Create)

	// Schedule
	api.Post("/schedule/create", handler.Schedule.CreateSchedule)
	api.Patch("/schedule/:ID", handler.Schedule.BeginSchedule)
}

func QuestionApiRouter(app *fiber.App, handler *rest.Handler) {
	api := app.Group("/questions")

	api.Get("/", handler.Question.GetQuestions)
	api.Get("/:id", handler.Question.GetQuestion)
	api.Post("/", handler.Question.CreateQuestion)
	api.Put("/:id", handler.Question.UpdateQuestion)
	api.Delete("/:id", handler.Question.DeleteQuestion)

}

func NisitQuestionRouter(app *fiber.App, handler *rest.Handler) {
	api := app.Group("/nisit-question")
	api.Get("/:nisit_id", handler.NisitQuestion.GetQuestionsByNisitId)
	api.Post("/:nisit_id/:question_id", handler.NisitQuestion.AssignQuestion)
	api.Delete("/:nisit_id/:question_id", handler.NisitQuestion.UnAssignQuestion)
	api.Put("/comment-score/:nisit_id/:question_id", handler.NisitQuestion.AssignCommentAndScore)
}

func GoogleAuthRouter(app *fiber.App, handler *rest.Handler) {
	authGoogle := app.Group("/auth/google")
	authGoogle.Post("/", handler.Auth.Login)
}

func InterviewRouter(app *fiber.App, handler *rest.Handler) {
	app.Get("/participant", handler.InterviewParticipant.GetInterviewParticipant)

	interview := app.Group("/interview")
	interview.Get("/", handler.Interview.GetAll)
	interview.Patch("/reserve/:ID", handler.InterviewParticipant.Reserve)
	interview.Patch("/unreserve/:ID", handler.InterviewParticipant.Unreserve)
	interview.Patch("/end/:ID", handler.Interview.EndInterview)

}
