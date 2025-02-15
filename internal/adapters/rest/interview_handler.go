package rest

import (
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
	"github.com/cnc-csku/recruiting-web-backend/domain/usecases"
	"github.com/cnc-csku/recruiting-web-backend/utils"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type InterviewHandler interface {
	Create(c *fiber.Ctx) error
	GetAll(c *fiber.Ctx) error
	GetOne(c *fiber.Ctx) error
	ReserveOne(c *fiber.Ctx) error
	UnreserveOne(c *fiber.Ctx) error
	EndInterview(c *fiber.Ctx) error
}

type interviewHandler struct {
	service usecases.InterviewUseCase
}

func NewInterviewHandler(service usecases.InterviewUseCase) InterviewHandler {
	return &interviewHandler{
		service: service,
	}
}

func (i interviewHandler) Create(c *fiber.Ctx) error {
	var req *requests.CreateInterviewRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	if err := utils.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(err)
	}

	err := i.service.CreateInterview(c, req)
	if err != nil {
		return err
	}

	return c.SendStatus(fiber.StatusCreated)
}

func (i interviewHandler) GetAll(c *fiber.Ctx) error {
	interviews, err := i.service.GetInterviews(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(interviews)
}

func (i interviewHandler) GetOne(c *fiber.Ctx) error {
	//TODO implement me
	panic("implement me")
}

func (i interviewHandler) ReserveOne(c *fiber.Ctx) error {
	var interviewId uuid.UUID
	if err := interviewId.Scan(c.Params("ID")); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	interview, err := i.service.ReserveInterview(c, interviewId.String())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(interview)

}

func (i interviewHandler) UnreserveOne(c *fiber.Ctx) error {
	var interviewId uuid.UUID
	if err := interviewId.Scan(c.Params("ID")); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	interview, err := i.service.UnreserveInterview(c, interviewId.String())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(interview)

}

// EndInterview implements InterviewHandler.
func (i *interviewHandler) EndInterview(c *fiber.Ctx) error {
	var interviewId uuid.UUID
	if err := interviewId.Scan(c.Params("ID")); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	interview, err := i.service.EndInterview(c, interviewId.String())
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(interview)
}
