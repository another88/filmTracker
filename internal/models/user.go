package models

import "time"

type User struct {
	ID           int       `json:"id" db:"id"`
	Username     string    `json:"username" db:"username"`
	Email        string    `json:"email" db:"email"`
	PasswordHash string    `json:"-" db:"password_hash"`
	GoogleID     string    `json:"-" db:"google_id"`
	AvatarURL    string    `json:"avatar_url" db:"avatar_url"`
	AuthProvider string    `json:"auth_provider" db:"auth_provider"` // "local" or "google"
	CreatedAt    time.Time `json:"created_at" db:"created_at"`
}

type Session struct {
	ID        int       `json:"id" db:"id"`
	UserID    int       `json:"user_id" db:"user_id"`
	Token     string    `json:"token" db:"token"`
	ExpiresAt time.Time `json:"expires_at" db:"expires_at"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}
