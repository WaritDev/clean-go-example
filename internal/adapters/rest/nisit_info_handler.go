package rest

import (
	"log"

	"github.com/cnc-csku/recruiting-web-backend/domain/exceptions"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
	"github.com/cnc-csku/recruiting-web-backend/domain/usecases"
	"github.com/cnc-csku/recruiting-web-backend/utils"
	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type NisitInfoHandler interface {
	Create(c *fiber.Ctx) error
	Edit(c *fiber.Ctx) error
	FindNisitInfoById(c *fiber.Ctx) error
	GetNisits(c *fiber.Ctx) error
	GetNisitForm(c *fiber.Ctx) error
	GetNistiFormById(c *fiber.Ctx) error
	UploadFile(c *fiber.Ctx) error
}

type nisitInfoHandler struct {
	service usecases.NisitInfoUseCase
}

func NewNisitInfoHandler(service usecases.NisitInfoUseCase) NisitInfoHandler {
	return &nisitInfoHandler{
		service: service,
	}
}

func (n *nisitInfoHandler) Create(c *fiber.Ctx) error {
	var req *requests.NisitInfoCreateRequest
	if err := c.BodyParser(&req); err != nil {
		c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Validate request
	if err := utils.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(err)
	}

	currUserId, err := utils.GetUserIDFromJWT(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	// Create Nisit Info
	if err := n.service.Create(c.Context(), req, currUserId); err != nil {
		switch err {
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
	}

	return c.SendStatus(fiber.StatusOK)
}

func (n *nisitInfoHandler) FindNisitInfoById(c *fiber.Ctx) error {
	var id uuid.UUID
	if err := id.Scan(c.Params("ID")); err != nil {
		c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	req := &requests.NisitInfoFindRequest{
		NisitInfoID: id.String(),
	}
	// Validate request
	if err := utils.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(err)
	}

	//find NisitInfo
	nisitInfo, err := n.service.GetNisitInfoById(c.Context(), req.NisitInfoID)
	if err != nil {
		switch err {
		case exceptions.ErrNisitInfoNotFound:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Nisit Info Not Found",
			})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(nisitInfo)
}

func (n *nisitInfoHandler) Edit(c *fiber.Ctx) error {
	id, err := utils.GetUserIDFromJWT(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
	if id == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": "id not found",
		})
	}
	var nisit_uuid uuid.UUID
	err = nisit_uuid.Scan(id)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	var req *requests.NisitInfoEditRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	// Validate request
	if err := utils.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(err)
	}

	// Update Nisit Info
	if err := n.service.Edit(c.Context(), req, nisit_uuid); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.SendStatus(fiber.StatusOK)
}

// GetNisits implements NisitInfoHandler.
func (n *nisitInfoHandler) GetNisits(c *fiber.Ctx) error {
	var req *requests.NisitInfosFilter
	err := c.BodyParser(&req)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
	res, err := n.service.GetNisitInfos(c.Context(), req)
	if err != nil {
		log.Fatal(err)
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(res)
}

// GetNisitForm implements NisitInfoHandler.
func (n *nisitInfoHandler) GetNisitForm(c *fiber.Ctx) error {
	userId , err:= utils.GetUserIDFromJWT(c)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}
	// print(userId)
	form, err := n.service.GetNisitInfosForm(c.Context(), userId)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(form)
}

// GetNistiFormById implements NisitInfoHandler.
func (n *nisitInfoHandler) GetNistiFormById(c *fiber.Ctx) error {
	id := c.Params("ID")
	form, err := n.service.GetNisitInfoFormByNisitUuid(c.Context(), id)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	return c.Status(fiber.StatusOK).JSON(form)
}

func (n *nisitInfoHandler) UploadFile(c *fiber.Ctx) error {
	file, err := c.FormFile("file")
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"message": err.Error(),
		})
	}

	res, err := n.service.Upload(c.Context(), file)
	if err != nil {
		switch err {
		case exceptions.ErrInvalidFileFormat:
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"message": "Invalid file format",
			})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"message": err.Error(),
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(res)
}
