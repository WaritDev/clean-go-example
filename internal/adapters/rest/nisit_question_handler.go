package rest

import (
	"github.com/cnc-csku/recruiting-web-backend/domain/exceptions"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
	"github.com/cnc-csku/recruiting-web-backend/domain/usecases"
	"github.com/gofiber/fiber/v2"
)

type NisitQuestionHandler interface {
	AssignQuestion(ctx *fiber.Ctx) error
	UnAssignQuestion(ctx *fiber.Ctx) error
	AssignScore(ctx *fiber.Ctx) error
	AssignComment(ctx *fiber.Ctx) error
	GetQuestionsByNisitId(ctx *fiber.Ctx) error
}

type nisitQuestionHandler struct {
	service usecases.NisitQuestionUseCase
}

func NewNisitQuestionHandler(handler usecases.NisitQuestionUseCase) NisitQuestionHandler {
	return &nisitQuestionHandler{
		service: handler,
	}
}

// AssignComment implements NisitQuestionHandler.
func (n *nisitQuestionHandler) AssignComment(ctx *fiber.Ctx) error {
	nisit_id := ctx.Params("nisit_id")
	question_id := ctx.Params("question_id")
	if nisit_id == "" || question_id == "" {
		return ctx.SendStatus(fiber.StatusBadRequest)
	}

	var req requests.NisitQuestionCommentRequest
	err := ctx.BodyParser(&req)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	err = n.service.AssignComment(ctx.Context(), nisit_id, question_id, req.Comment)
	switch err {
	case exceptions.ErrNoQuestionFoundInThisNisit:
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	case nil:
		return ctx.SendStatus(fiber.StatusOK)
	default:
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
}

// AssignQuestion implements NisitQuestionHandler.
func (n *nisitQuestionHandler) AssignQuestion(ctx *fiber.Ctx) error {
	nisit_id := ctx.Params("nisit_id")
	question_id := ctx.Params("question_id")
	if nisit_id == "" || question_id == "" {
		return ctx.SendStatus(fiber.StatusBadRequest)
	}

	err := n.service.AssignQuestion(ctx.Context(), nisit_id, question_id)

	switch err {
	case exceptions.ErrNisitInfoNotFound:
	case exceptions.ErrQuestionNotFound:
	case exceptions.ErrQuestionAlreadyAssign:
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	case nil:
		return ctx.SendStatus(fiber.StatusOK)
	default:
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return ctx.SendStatus(fiber.StatusInternalServerError)

}

// AssignScore implements NisitQuestionHandler.
func (n *nisitQuestionHandler) AssignScore(ctx *fiber.Ctx) error {
	nisit_id := ctx.Params("nisit_id")
	question_id := ctx.Params("question_id")
	if nisit_id == "" || question_id == "" {
		return ctx.SendStatus(fiber.StatusBadRequest)
	}

	var req requests.NisitQuestionScoreRequest
	err := ctx.BodyParser(&req)
	if err != nil {
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	err = n.service.AssignScore(ctx.Context(), nisit_id, question_id, req.Score)
	switch err {
	case exceptions.ErrNoQuestionFoundInThisNisit:
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	case nil:
		return ctx.SendStatus(fiber.StatusOK)
	default:
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
}

// GetQuestionsByNisitId implements NisitQuestionHandler.
func (n *nisitQuestionHandler) GetQuestionsByNisitId(ctx *fiber.Ctx) error {
	nisit_id := ctx.Params("nisit_id")
	if nisit_id == "" {
		return ctx.SendStatus(fiber.StatusBadRequest)
	}

	nisitQuestions, err := n.service.GetAssignedQuestion(ctx.Context(), nisit_id)
	switch err {
	case exceptions.ErrNisitInfoNotFound:
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	case nil:
		return ctx.Status(fiber.StatusOK).JSON(nisitQuestions)
	default:
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

}

// UnAssignQuestion implements NisitQuestionHandler.
func (n *nisitQuestionHandler) UnAssignQuestion(ctx *fiber.Ctx) error {
	nisit_id := ctx.Params("nisit_id")
	question_id := ctx.Params("question_id")
	if nisit_id == "" || question_id == "" {
		return ctx.SendStatus(fiber.StatusBadRequest)
	}

	err := n.service.UnAssignQuestion(ctx.Context(), nisit_id, question_id)

	switch err {
	case exceptions.ErrNisitInfoNotFound:
	case exceptions.ErrQuestionNotFound:
		return ctx.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	case nil:
		return ctx.SendStatus(fiber.StatusOK)
	default:
		return ctx.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
	return ctx.SendStatus(fiber.StatusInternalServerError)

}
