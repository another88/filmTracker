package middleware

import (
	"strings"

	"github.com/another/streamwait/internal/service"
	"github.com/gofiber/fiber/v2"
)

const (
	UserContextKey = "current_user"
	SessionCookie  = "streamwait_session"
)

func AuthRequired(authService service.AuthService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		token := extractToken(c)
		if token == "" {
			if isAPIRequest(c) {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"error": "authentication required",
				})
			}
			return c.Redirect("/login")
		}

		user, err := authService.GetCurrentUser(c.Context(), token)
		if err != nil {
			if isAPIRequest(c) {
				return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
					"error": "invalid or expired session",
				})
			}
			return c.Redirect("/login")
		}

		c.Locals(UserContextKey, user)
		return c.Next()
	}
}

func AuthOptional(authService service.AuthService) fiber.Handler {
	return func(c *fiber.Ctx) error {
		token := extractToken(c)
		if token == "" {
			return c.Next()
		}

		user, err := authService.GetCurrentUser(c.Context(), token)
		if err == nil {
			c.Locals(UserContextKey, user)
		}

		return c.Next()
	}
}

func extractToken(c *fiber.Ctx) string {
	// 1. Check cookie (web)
	token := c.Cookies(SessionCookie)
	if token != "" {
		return token
	}

	// 2. Check Authorization header (API/mobile)
	auth := c.Get("Authorization")
	if strings.HasPrefix(auth, "Bearer ") {
		return strings.TrimPrefix(auth, "Bearer ")
	}

	return ""
}

func isAPIRequest(c *fiber.Ctx) bool {
	return strings.HasPrefix(c.Path(), "/api/")
}
