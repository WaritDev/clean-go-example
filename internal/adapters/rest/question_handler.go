package rest

import (
	"database/sql"

	"github.com/cnc-csku/recruiting-web-backend/domain/exceptions"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
	"github.com/cnc-csku/recruiting-web-backend/domain/responses"
	"github.com/cnc-csku/recruiting-web-backend/domain/usecases"
	"github.com/gofiber/fiber/v2"
)

type QuestionHandler interface {
	CreateQuestion(ctx *fiber.Ctx) error
	GetQuestion(ctx *fiber.Ctx) error
	GetQuestions(ctx *fiber.Ctx) error
	UpdateQuestion(ctx *fiber.Ctx) error
	DeleteQuestion(ctx *fiber.Ctx) error
}

type questionHandler struct {
	service usecases.QusetionUseCase
}

func NewQuestionHandler(handler usecases.QusetionUseCase) QuestionHandler {
	return &questionHandler{
		service: handler,
	}
}

// CreateQuestion implements QuestionHandler.
func (q *questionHandler) CreateQuestion(ctx *fiber.Ctx) error {
	var createQuestionRequest requests.CreateQuestionRequest

	if err := ctx.BodyParser(&createQuestionRequest); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	err := q.service.AddQuestion(ctx.Context(), &createQuestionRequest)

	switch err {
	case exceptions.ErrFieldRequired, exceptions.ErrInvalidEnumType:
		{
			return ctx.SendStatus(fiber.StatusBadRequest)
		}
	case nil:
		{
			return ctx.SendStatus(fiber.StatusOK)
		}
	default:
		{
			return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})

		}
	}
}

// DeleteQuestion implements QuestionHandler.
func (q *questionHandler) DeleteQuestion(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	err := q.service.DeleteQuestion(ctx.Context(), id)

	switch {
	case err == sql.ErrNoRows:
		{
			return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"message": "no row founded",
			})
		}
	case err != nil:
		{
			return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"err": err.Error(),
			})
		}
	}

	return ctx.SendStatus(fiber.StatusOK)
}

// GetQuestion implements QuestionHandler.
func (q *questionHandler) GetQuestion(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	var questionResponse *responses.QuestionResponse
	questionResponse, err := q.service.GetQuestionById(ctx.Context(), id)

	switch {
	case err == sql.ErrNoRows:
		{
			return ctx.SendStatus(fiber.StatusNotFound)
		}
	case err != nil:
		{
			return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"err": err.Error(),
			})
		}
	}

	return ctx.Status(fiber.StatusOK).JSON(questionResponse)

}

// GetQuestions implements QuestionHandler.
func (q *questionHandler) GetQuestions(ctx *fiber.Ctx) error {
	var filter *requests.FilterQuestion = nil
	body := ctx.Body()
	if len(body) != 0 {
		if err := ctx.BodyParser(&filter); err != nil {
			return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
	}

	questions, err := q.service.GetQuestions(ctx.Context(), filter)

	switch {
	case err == sql.ErrNoRows:
		{
			return ctx.SendStatus(fiber.StatusNotFound)
		}
	case err != nil:
		{
			return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"err": err.Error(),
			})
		}
	}

	return ctx.Status(fiber.StatusOK).JSON(questions)

}

// UpdateQuestion implements QuestionHandler.
func (q *questionHandler) UpdateQuestion(ctx *fiber.Ctx) error {
	id := ctx.Params("id")

	var req *requests.EditQuestionRequest
	if err := ctx.BodyParser(&req); err != nil {
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"err": err.Error(),
		})
	}

	res ,  err := q.service.UpdateQuestion(ctx.Context(), id, req)

	switch {
	case err == sql.ErrNoRows:
		{
			return ctx.Status(fiber.StatusNotFound).JSON(fiber.Map{
				"message": "no row founded",
			})
		}
	case err != nil:
		{
			return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"err": err.Error(),
			})
		}
	}

	return ctx.Status(fiber.StatusOK).JSON(res)

}
