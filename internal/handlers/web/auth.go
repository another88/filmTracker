package web

import (
	"log"
	"time"

	"github.com/another/streamwait/internal/middleware"
	"github.com/another/streamwait/internal/service"
	"github.com/another/streamwait/internal/views"
	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	authService service.AuthService
}

func NewAuthHandler(authService service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

func (h *AuthHandler) LoginPage(c *fiber.Ctx) error {
	return render(c, views.LoginPage("", h.authService.GetGoogleAuthURL()))
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	email := c.FormValue("email")
	password := c.FormValue("password")

	user, session, err := h.authService.Login(c.Context(), email, password)
	if err != nil {
		log.Printf("login error: %v", err)
		return render(c, views.LoginPage(err.Error(), h.authService.GetGoogleAuthURL()))
	}

	setSessionCookie(c, session.Token, session.ExpiresAt)
	_ = user
	return c.Redirect("/")
}

func (h *AuthHandler) RegisterPage(c *fiber.Ctx) error {
	return render(c, views.RegisterPage("", h.authService.GetGoogleAuthURL()))
}

func (h *AuthHandler) Register(c *fiber.Ctx) error {
	username := c.FormValue("username")
	email := c.FormValue("email")
	password := c.FormValue("password")

	user, session, err := h.authService.Register(c.Context(), username, email, password)
	if err != nil {
		log.Printf("register error: %v", err)
		return render(c, views.RegisterPage(err.Error(), h.authService.GetGoogleAuthURL()))
	}

	setSessionCookie(c, session.Token, session.ExpiresAt)
	_ = user
	return c.Redirect("/")
}

func (h *AuthHandler) GoogleCallback(c *fiber.Ctx) error {
	code := c.Query("code")
	if code == "" {
		return render(c, views.LoginPage("Google авторизация не удалась", h.authService.GetGoogleAuthURL()))
	}

	user, session, err := h.authService.GoogleAuth(c.Context(), code)
	if err != nil {
		log.Printf("google auth error: %v", err)
		return render(c, views.LoginPage("Ошибка Google авторизации: "+err.Error(), h.authService.GetGoogleAuthURL()))
	}

	setSessionCookie(c, session.Token, session.ExpiresAt)
	_ = user
	return c.Redirect("/")
}

func (h *AuthHandler) Logout(c *fiber.Ctx) error {
	token := c.Cookies(middleware.SessionCookie)
	if token != "" {
		_ = h.authService.Logout(c.Context(), token)
	}

	c.Cookie(&fiber.Cookie{
		Name:     middleware.SessionCookie,
		Value:    "",
		Expires:  time.Now().Add(-1 * time.Hour),
		HTTPOnly: true,
		SameSite: "Lax",
		Path:     "/",
	})

	return c.Redirect("/login")
}

func setSessionCookie(c *fiber.Ctx, token string, expiresAt time.Time) {
	c.Cookie(&fiber.Cookie{
		Name:     middleware.SessionCookie,
		Value:    token,
		Expires:  expiresAt,
		HTTPOnly: true,
		SameSite: "Lax",
		Path:     "/",
	})
}
