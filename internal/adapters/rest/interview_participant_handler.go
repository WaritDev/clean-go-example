package rest

import (
	"errors"

	"github.com/cnc-csku/recruiting-web-backend/domain/exceptions"
	"github.com/cnc-csku/recruiting-web-backend/domain/usecases"
	"github.com/cnc-csku/recruiting-web-backend/utils"
	"github.com/gofiber/fiber/v2"
)

type InterviewParticipantHandler interface {
	Reserve(c *fiber.Ctx) error
	Unreserve(c *fiber.Ctx) error
	GetInterviewParticipants(c *fiber.Ctx) error
	GetInterviewParticipant(c *fiber.Ctx) error
}

type interviewParticipantHandler struct {
	service usecases.InterviewParticipantUsecase
}

func NewInterviewParticipantHandler(service usecases.InterviewParticipantUsecase) InterviewParticipantHandler {
	return &interviewParticipantHandler{
		service: service,
	}
}

// GetInterviewParticipant implements InterviewParticipantHandler.
func (i *interviewParticipantHandler) GetInterviewParticipant(c *fiber.Ctx) error {
	userID, err := utils.GetUserIDFromJWT(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
	if userID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "userID not found",
		})
	}
	interviews, err := i.service.GetParticipantsInterviewTime(c.Context(), userID)
	if err != nil && errors.Is(err, exceptions.ErrUserNotFound) {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(interviews)
}

// GetInterviewParticipants implements InterviewParticipantHandler.
func (i *interviewParticipantHandler) GetInterviewParticipants(c *fiber.Ctx) error {
	interviews, err := i.service.GetAllParticipantsInterviewTime(c.Context())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(interviews)
}

// Reserve implements InterviewParticipantHandler.
func (i *interviewParticipantHandler) Reserve(c *fiber.Ctx) error {
	userID, err := utils.GetUserIDFromJWT(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
	interviewID := c.Params("ID")
	if userID == "" || interviewID == "" {
		return c.SendStatus(fiber.StatusBadRequest)
	}
	err = i.service.ReserveOne(c.Context(), userID, interviewID)
	switch err {
	case nil:
		return c.SendStatus(fiber.StatusOK)
	case exceptions.ErrInterviewNotFound:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	case exceptions.ErrUserNotFound:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	case exceptions.ErrAlreadyReserved:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

}

// Unreserve implements InterviewParticipantHandler.
func (i *interviewParticipantHandler) Unreserve(c *fiber.Ctx) error {
	userID, err := utils.GetUserIDFromJWT(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
	interviewID := c.Params("ID")
	if userID == "" || interviewID == "" {
		return c.SendStatus(fiber.StatusBadRequest)
	}
	err = i.service.UnreserveOne(c.Context(), userID, interviewID)
	switch err {
	case nil:
		return c.SendStatus(fiber.StatusOK)
	case exceptions.ErrInterviewNotFound:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	case exceptions.ErrUserNotFound:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	case exceptions.ErrNotReserved:
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	default:
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
}
