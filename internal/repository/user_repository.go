package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/another/streamwait/internal/models"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository interface {
	Create(ctx context.Context, user *models.User) (*models.User, error)
	GetByID(ctx context.Context, id int) (*models.User, error)
	GetByEmail(ctx context.Context, email string) (*models.User, error)
	GetByGoogleID(ctx context.Context, googleID string) (*models.User, error)
	UpdateGoogleID(ctx context.Context, userID int, googleID, avatarURL string) error
}

type userRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) UserRepository {
	return &userRepository{pool: pool}
}

func (r *userRepository) Create(ctx context.Context, user *models.User) (*models.User, error) {
	query := `INSERT INTO users (username, email, password_hash, google_id, avatar_url, auth_provider, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, username, email, password_hash, google_id, avatar_url, auth_provider, created_at`

	var u models.User
	err := r.pool.QueryRow(ctx, query,
		user.Username, user.Email, user.PasswordHash, user.GoogleID,
		user.AvatarURL, user.AuthProvider, time.Now(),
	).Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.GoogleID, &u.AvatarURL, &u.AuthProvider, &u.CreatedAt)
	if err != nil {
		return nil, fmt.Errorf("create user: %w", err)
	}
	return &u, nil
}

func (r *userRepository) GetByID(ctx context.Context, id int) (*models.User, error) {
	query := `SELECT id, username, email, password_hash, google_id, avatar_url, auth_provider, created_at
		FROM users WHERE id = $1`

	var u models.User
	err := r.pool.QueryRow(ctx, query, id).Scan(
		&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.GoogleID, &u.AvatarURL, &u.AuthProvider, &u.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get user by id: %w", err)
	}
	return &u, nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	query := `SELECT id, username, email, password_hash, google_id, avatar_url, auth_provider, created_at
		FROM users WHERE email = $1`

	var u models.User
	err := r.pool.QueryRow(ctx, query, email).Scan(
		&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.GoogleID, &u.AvatarURL, &u.AuthProvider, &u.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get user by email: %w", err)
	}
	return &u, nil
}

func (r *userRepository) GetByGoogleID(ctx context.Context, googleID string) (*models.User, error) {
	query := `SELECT id, username, email, password_hash, google_id, avatar_url, auth_provider, created_at
		FROM users WHERE google_id = $1`

	var u models.User
	err := r.pool.QueryRow(ctx, query, googleID).Scan(
		&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.GoogleID, &u.AvatarURL, &u.AuthProvider, &u.CreatedAt,
	)
	if err != nil {
		return nil, fmt.Errorf("get user by google_id: %w", err)
	}
	return &u, nil
}

func (r *userRepository) UpdateGoogleID(ctx context.Context, userID int, googleID, avatarURL string) error {
	query := `UPDATE users SET google_id = $1, avatar_url = $2, auth_provider = 'google' WHERE id = $3`
	_, err := r.pool.Exec(ctx, query, googleID, avatarURL, userID)
	if err != nil {
		return fmt.Errorf("update google_id: %w", err)
	}
	return nil
}
