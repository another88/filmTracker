package api

import (
	"log"

	"github.com/another/streamwait/internal/middleware"
	"github.com/another/streamwait/internal/service"
	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	authService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	type request struct {
		Username string `json:"username"`
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var req request
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	user, session, err := h.authService.Register(c.Context(), req.Username, req.Email, req.Password)
	if err != nil {
		log.Printf("api register error: %v", err)
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"user":  user,
		"token": session.Token,
	})
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	type request struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}

	var req request
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	user, session, err := h.authService.Login(c.Context(), req.Email, req.Password)
	if err != nil {
		log.Printf("api login error: %v", err)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"user":  user,
		"token": session.Token,
	})
}

func (h *AuthHandler) GoogleAuth(c *fiber.Ctx) error {
	type request struct {
		Code string `json:"code"`
	}

	var req request
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "invalid request body",
		})
	}

	if req.Code == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "authorization code is required",
		})
	}

	user, session, err := h.authService.GoogleAuth(c.Context(), req.Code)
	if err != nil {
		log.Printf("api google auth error: %v", err)
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"user":  user,
		"token": session.Token,
	})
}

func (h *AuthHandler) Me(c *fiber.Ctx) error {
	token := c.Get("Authorization")
	if len(token) > 7 {
		token = token[7:] // Remove "Bearer "
	}

	user, err := h.authService.GetCurrentUser(c.Context(), token)
	if err != nil {
		return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
			"error": "invalid or expired session",
		})
	}

	return c.JSON(fiber.Map{
		"user": user,
	})
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	token := c.Get("Authorization")
	if len(token) > 7 {
		token = token[7:]
	}
	if token == "" {
		token = c.Cookies(middleware.SessionCookie)
	}

	if token != "" {
		_ = h.authService.Logout(c.Context(), token)
	}

	return c.JSON(fiber.Map{
		"message": "logged out",
	})
}
