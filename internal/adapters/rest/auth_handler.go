package rest

import (
	"github.com/cnc-csku/recruiting-web-backend/domain/exceptions"
	"github.com/cnc-csku/recruiting-web-backend/domain/requests"
	"github.com/cnc-csku/recruiting-web-backend/domain/usecases"
	"github.com/cnc-csku/recruiting-web-backend/utils"
	"github.com/gofiber/fiber/v2"
)

type AuthHandler interface {
	Login(c *fiber.Ctx) error
	Callback(c *fiber.Ctx) error
	GoogleSignIn(c *fiber.Ctx) error
}

type authHandler struct {
	service usecases.AuthUseCase
}

func NewAuthHandler(service usecases.AuthUseCase) AuthHandler {
	return &authHandler{
		service: service,
	}
}

func (a authHandler) Login(c *fiber.Ctx) error {
	var req *requests.AuthLoginRequest
	if err := c.BodyParser(&req); err != nil {
		c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	//Validate request
	if err := utils.ValidateStruct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(err)
	}

	// Login user
	user, err := a.service.Login(c.Context(), req)
	if err != nil {
		switch err {
		case exceptions.ErrLoginFailed:
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "Login failed",
			})
		default:
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": err.Error(),
			})
		}
	}

	return c.Status(fiber.StatusOK).JSON(user)
}

func (a authHandler) GoogleSignIn(c *fiber.Ctx) error {
	url := a.service.GoogleSignIn()

	if url == "" {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"message": "Google signIn failed",
		})
	}

	return c.Status(fiber.StatusOK).Redirect(url)
}

func (a authHandler) Callback(c *fiber.Ctx) error {
	res, err := a.service.GoogleCallback(c)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": err.Error(),
		})
	}
	return c.Status(fiber.StatusOK).JSON(res)
}
