package domain

import (
	"context"
	"time"
)

type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByEmail(ctx context.Context, email string) (*User, error)
	GetByUsername(ctx context.Context, username string) (*User, error)
	GetByID(ctx context.Context, userID string) (*User, error)
	Update(ctx context.Context, userID string, updates *UserUpdates) error
	Delete(ctx context.Context, userID string) error
	ExistsByEmail(ctx context.Context, email string) (bool, error)
}

type SessionRepository interface {
	CreateSession(ctx context.Context, userID string, token string, ttl time.Duration) error
	GetSession(ctx context.Context, token string) (*Session, error)
	DeleteSession(ctx context.Context, token string) error
	DeleteUserSessions(ctx context.Context, userID string) error
	RefreshSession(ctx context.Context, token string, ttl time.Duration) error
}

type DistributedLockRepository interface {
	AcquireLock(ctx context.Context, key string, ttl time.Duration) (bool, error)
	ReleaseLock(ctx context.Context, key string) error
	ExtendLock(ctx context.Context, key string, ttl time.Duration) error
}

type FileUploadRepository interface {
	CreateUploadSession(ctx context.Context, userID string, ttl time.Duration) (string, error)
	GetUploadSession(ctx context.Context, sessionID string) (*UploadSession, error)
	DeleteUploadSession(ctx context.Context, sessionID string) error
	SaveFile(ctx context.Context, sessionID string, filename string, data []byte) (string, error)
}
