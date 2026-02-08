package domain

import "time"

type User struct {
	ID           string    `json:"id"`
	Email        string    `json:"email"`
	Username     string    `json:"username,omitempty"`
	FirstName    string    `json:"first_name"`
	LastName     string    `json:"last_name"`
	DateOfBirth  time.Time `json:"date_of_birth"`
	CountryID    string    `json:"country_id"`
	UserPhoto    string    `json:"user_photo,omitempty"`
	Role         UserRole  `json:"role"`
	PasswordHash string    `json:"-"`
	RegisteredAt time.Time `json:"registered_at"`
}

type UserRole string

const (
	UserRoleUser  UserRole = "USER"
	UserRoleAdmin UserRole = "ADMIN"
)

type AuthResult struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	User      *User     `json:"user"`
}

type Session struct {
	Token     string    `json:"token"`
	UserID    string    `json:"user_id"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

type UploadSession struct {
	SessionID string            `json:"session_id"`
	UserID    string            `json:"user_id"`
	FileName  string            `json:"file_name"`
	FileSize  int64             `json:"file_size"`
	Progress  int               `json:"progress"`
	CreatedAt time.Time         `json:"created_at"`
	Metadata  map[string]string `json:"metadata,omitempty"`
}

type RegisterRequest struct {
	Email             string    `json:"email" validate:"required,email"`
	Password          string    `json:"password" validate:"required,min=8"`
	FirstName         string    `json:"first_name" validate:"required"`
	LastName          string    `json:"last_name" validate:"required"`
	DateOfBirth       time.Time `json:"date_of_birth" validate:"required"`
	CountryID         string    `json:"country_id" validate:"required,uuid"`
	Username          string    `json:"username,omitempty"`
	UploadSessionID   string    `json:"upload_session_id,omitempty"`
}

type UserUpdates struct {
	FirstName   *string    `json:"first_name,omitempty"`
	LastName    *string    `json:"last_name,omitempty"`
	DateOfBirth *time.Time `json:"date_of_birth,omitempty"`
	CountryID   *string    `json:"country_id,omitempty"`
	Username    *string    `json:"username,omitempty"`
	UserPhoto   *string    `json:"user_photo,omitempty"`
}
