package rest

import (
	"errors"
	"github.com/cnc-csku/recruiting-web-backend/domain/exceptions"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
	"github.com/cnc-csku/recruiting-web-backend/domain/usecases"
	"github.com/cnc-csku/recruiting-web-backend/utils"
	"github.com/gofiber/fiber/v2"
)

type ScheduleHandler interface {
	GetCurrent(c *fiber.Ctx) error
	BeginSchedule(c *fiber.Ctx) error
	CreateSchedule(c *fiber.Ctx) error
}

type scheduleHandler struct {
	service usecases.ScheduleUseCase
}

func NewScheduleHandler(handler usecases.ScheduleUseCase) ScheduleHandler {
	return &scheduleHandler{
		service: handler,
	}
}

func (s scheduleHandler) GetCurrent(c *fiber.Ctx) error {
	schedule, err := s.service.GetCurrent(c.Context())

	switch {
	case errors.Is(err, exceptions.ErrScheduleNotFound):
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": err.Error(),
		})
	case errors.Is(err, exceptions.ErrInternalServerError):
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(schedule)
}

func (s scheduleHandler) BeginSchedule(c *fiber.Ctx) error {
	scheduleID := c.Params("ID")

	err := s.service.BeginSchedule(c.Context(), scheduleID)

	switch {
	case errors.Is(err, exceptions.ErrScheduleNotFound):
		return c.Status(fiber.StatusNotFound).JSON(fiber.Map{
			"message": err.Error(),
		})
	case errors.Is(err, exceptions.ErrInternalServerError):
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "success",
	})
}

func (s scheduleHandler) CreateSchedule(c *fiber.Ctx) error {
	var request []requests.ScheduleCreateRequest
	if err := c.BodyParser(&request); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	for _, schedule := range request {
		if err := utils.ValidateStruct(schedule); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(err)
		}
	}

	err := s.service.CreateMany(c.Context(), request)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": "success",
	})
}
