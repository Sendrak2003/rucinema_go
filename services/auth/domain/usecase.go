package domain

import "context"

type AuthUseCase interface {
	Register(ctx context.Context, req *RegisterRequest) (*AuthResult, error)
	Login(ctx context.Context, email, password string) (*AuthResult, error)
	LoginByUsername(ctx context.Context, username, password string) (*AuthResult, error)
	ValidateToken(ctx context.Context, token string) (*User, error)
	RefreshToken(ctx context.Context, token string) (*AuthResult, error)
	Logout(ctx context.Context, userID string) error
	GetProfile(ctx context.Context, userID string) (*User, error)
	UpdateProfile(ctx context.Context, userID string, updates *UserUpdates) error
	UploadPhoto(ctx context.Context, userID string, file []byte, filename string) (string, error)
	ChangePassword(ctx context.Context, userID, oldPassword, newPassword string) error
}

type PasswordService interface {
	HashPassword(password string) (string, error)
	CheckPassword(password, hash string) error
	ValidatePasswordStrength(password string) error
}

type JWTService interface {
	GenerateToken(user *User) (string, error)
	ValidateToken(token string) (*User, error)
	RefreshToken(token string) (string, error)
}
