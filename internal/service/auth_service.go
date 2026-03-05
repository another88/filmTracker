package service

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/another/streamwait/internal/models"
	"github.com/another/streamwait/internal/repository"
	"golang.org/x/crypto/bcrypt"
)

type AuthService interface {
	Register(ctx context.Context, username, email, password string) (*models.User, *models.Session, error)
	Login(ctx context.Context, email, password string) (*models.User, *models.Session, error)
	GoogleAuth(ctx context.Context, code string) (*models.User, *models.Session, error)
	Logout(ctx context.Context, token string) error
	GetCurrentUser(ctx context.Context, token string) (*models.User, error)
	GetGoogleAuthURL() string
}

type GoogleConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

type authService struct {
	userRepo    repository.UserRepository
	sessionRepo repository.SessionRepository
	google      GoogleConfig
}

func NewAuthService(
	userRepo repository.UserRepository,
	sessionRepo repository.SessionRepository,
	google GoogleConfig,
) AuthService {
	return &authService{
		userRepo:    userRepo,
		sessionRepo: sessionRepo,
		google:      google,
	}
}

func (s *authService) Register(ctx context.Context, username, email, password string) (*models.User, *models.Session, error) {
	username = strings.TrimSpace(username)
	email = strings.TrimSpace(strings.ToLower(email))

	if username == "" || email == "" || password == "" {
		return nil, nil, fmt.Errorf("all fields are required")
	}
	if len(password) < 6 {
		return nil, nil, fmt.Errorf("password must be at least 6 characters")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, nil, fmt.Errorf("hash password: %w", err)
	}

	user := &models.User{
		Username:     username,
		Email:        email,
		PasswordHash: string(hash),
		AuthProvider: "local",
	}

	created, err := s.userRepo.Create(ctx, user)
	if err != nil {
		return nil, nil, fmt.Errorf("create user: %w", err)
	}

	session, err := s.createSession(ctx, created.ID)
	if err != nil {
		return nil, nil, err
	}

	return created, session, nil
}

func (s *authService) Login(ctx context.Context, email, password string) (*models.User, *models.Session, error) {
	email = strings.TrimSpace(strings.ToLower(email))

	user, err := s.userRepo.GetByEmail(ctx, email)
	if err != nil {
		return nil, nil, fmt.Errorf("invalid email or password")
	}

	if user.PasswordHash == "" {
		return nil, nil, fmt.Errorf("this account uses Google sign-in")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, nil, fmt.Errorf("invalid email or password")
	}

	session, err := s.createSession(ctx, user.ID)
	if err != nil {
		return nil, nil, err
	}

	return user, session, nil
}

func (s *authService) GetGoogleAuthURL() string {
	return fmt.Sprintf(
		"https://accounts.google.com/o/oauth2/v2/auth?client_id=%s&redirect_uri=%s&response_type=code&scope=openid%%20email%%20profile&access_type=offline",
		s.google.ClientID, s.google.RedirectURL,
	)
}

type googleTokenResponse struct {
	AccessToken string `json:"access_token"`
	IDToken     string `json:"id_token"`
	ExpiresIn   int    `json:"expires_in"`
	TokenType   string `json:"token_type"`
}

type googleUserInfo struct {
	Sub     string `json:"sub"`
	Email   string `json:"email"`
	Name    string `json:"name"`
	Picture string `json:"picture"`
}

func (s *authService) GoogleAuth(ctx context.Context, code string) (*models.User, *models.Session, error) {
	// Exchange code for token
	tokenResp, err := s.exchangeGoogleCode(code)
	if err != nil {
		return nil, nil, fmt.Errorf("google token exchange: %w", err)
	}

	// Get user info
	userInfo, err := s.getGoogleUserInfo(tokenResp.AccessToken)
	if err != nil {
		return nil, nil, fmt.Errorf("google user info: %w", err)
	}

	// Check if user exists by Google ID
	user, err := s.userRepo.GetByGoogleID(ctx, userInfo.Sub)
	if err == nil && user != nil {
		session, err := s.createSession(ctx, user.ID)
		if err != nil {
			return nil, nil, err
		}
		return user, session, nil
	}

	// Check if user exists by email (link accounts)
	user, err = s.userRepo.GetByEmail(ctx, userInfo.Email)
	if err == nil && user != nil {
		_ = s.userRepo.UpdateGoogleID(ctx, user.ID, userInfo.Sub, userInfo.Picture)
		user.GoogleID = userInfo.Sub
		user.AvatarURL = userInfo.Picture
		session, err := s.createSession(ctx, user.ID)
		if err != nil {
			return nil, nil, err
		}
		return user, session, nil
	}

	// Create new user
	newUser := &models.User{
		Username:     userInfo.Name,
		Email:        userInfo.Email,
		GoogleID:     userInfo.Sub,
		AvatarURL:    userInfo.Picture,
		AuthProvider: "google",
	}

	created, err := s.userRepo.Create(ctx, newUser)
	if err != nil {
		return nil, nil, fmt.Errorf("create google user: %w", err)
	}

	session, err := s.createSession(ctx, created.ID)
	if err != nil {
		return nil, nil, err
	}

	return created, session, nil
}

func (s *authService) Logout(ctx context.Context, token string) error {
	return s.sessionRepo.DeleteByToken(ctx, token)
}

func (s *authService) GetCurrentUser(ctx context.Context, token string) (*models.User, error) {
	if token == "" {
		return nil, fmt.Errorf("no token provided")
	}

	session, err := s.sessionRepo.GetByToken(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("invalid or expired session")
	}

	user, err := s.userRepo.GetByID(ctx, session.UserID)
	if err != nil {
		return nil, fmt.Errorf("user not found")
	}

	return user, nil
}

func (s *authService) createSession(ctx context.Context, userID int) (*models.Session, error) {
	token, err := generateToken(32)
	if err != nil {
		return nil, fmt.Errorf("generate session token: %w", err)
	}

	session := &models.Session{
		UserID:    userID,
		Token:     token,
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour), // 30 days
	}

	created, err := s.sessionRepo.Create(ctx, session)
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	return created, nil
}

func (s *authService) exchangeGoogleCode(code string) (*googleTokenResponse, error) {
	resp, err := http.PostForm("https://oauth2.googleapis.com/token", map[string][]string{
		"code":          {code},
		"client_id":     {s.google.ClientID},
		"client_secret": {s.google.ClientSecret},
		"redirect_uri":  {s.google.RedirectURL},
		"grant_type":    {"authorization_code"},
	})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("token exchange failed (%d): %s", resp.StatusCode, string(body))
	}

	var tokenResp googleTokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return nil, err
	}

	return &tokenResp, nil
}

func (s *authService) getGoogleUserInfo(accessToken string) (*googleUserInfo, error) {
	req, err := http.NewRequest("GET", "https://www.googleapis.com/oauth2/v3/userinfo", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+accessToken)

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("userinfo failed (%d): %s", resp.StatusCode, string(body))
	}

	var info googleUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil {
		return nil, err
	}

	return &info, nil
}

func generateToken(length int) (string, error) {
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return hex.EncodeToString(bytes), nil
}
