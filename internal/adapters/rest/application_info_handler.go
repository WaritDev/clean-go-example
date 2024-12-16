package rest

import (
	"github.com/cnc-csku/recruiting-web-backend/domain/exceptions"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
	"github.com/cnc-csku/recruiting-web-backend/domain/usecases"
	"github.com/cnc-csku/recruiting-web-backend/utils"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type ApplicationInfoHandler interface {
	FindByApplicationInfoId(c *fiber.Ctx) error
}

type applicationInfoHandler struct {
	service usecases.ApplicationInfoUseCase
}

func NewApplicationHandler(service usecases.ApplicationInfoUseCase) ApplicationInfoHandler {
	return &applicationInfoHandler{
		service: service,
	}
}

func (a *applicationInfoHandler) FindByApplicationInfoId(c *fiber.Ctx) error {
	var id uuid.UUID
	if err := id.Scan(c.Params("ID")) ; err != nil {
		c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	req := &requests.ApplicationInfoFindRequest{
		ApplicationInfoID: id.String(),
	}
	// Validate request
	if err := utils.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(err)
	}
	
	// Find ApplicationInfo
	applicationInfo, err := a.service.GetApplicationInfoById(c.Context(), req)
	if err != nil {
		switch err {
		case exceptions.ErrApplicationInfoNotFound :
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Application Info Not Found",
			})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(applicationInfo)
}