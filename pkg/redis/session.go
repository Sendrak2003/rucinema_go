package redis

import (
	"context"
	"fmt"
	"time"
)

type SessionData struct {
	UserID     string            `json:"user_id"`
	Role       string            `json:"role"`
	CreatedAt  time.Time         `json:"created_at"`
	LastAccess time.Time         `json:"last_access"`
	Metadata   map[string]string `json:"metadata,omitempty"`
}

type SessionRepository interface {
	CreateSession(ctx context.Context, token string, data *SessionData, ttl time.Duration) error
	GetSession(ctx context.Context, token string) (*SessionData, error)
	UpdateSession(ctx context.Context, token string, data *SessionData, ttl time.Duration) error
	DeleteSession(ctx context.Context, token string) error
	DeleteUserSessions(ctx context.Context, userID string) error
	RefreshSession(ctx context.Context, token string, ttl time.Duration) error
	SessionExists(ctx context.Context, token string) (bool, error)
	GetUserSessions(ctx context.Context, userID string) ([]string, error)
}

type sessionRepository struct {
	client *Client
	cache  CacheRepository
}

func NewSessionRepository(client *Client) SessionRepository {
	return &sessionRepository{
		client: client,
		cache:  NewCacheRepository(client),
	}
}

func sessionKey(token string) string {
	return fmt.Sprintf("session:%s", token)
}

func userSessionsKey(userID string) string {
	return fmt.Sprintf("user:sessions:%s", userID)
}

func (r *sessionRepository) CreateSession(ctx context.Context, token string, data *SessionData, ttl time.Duration) error {
	if token == "" {
		return fmt.Errorf("token cannot be empty")
	}
	if data == nil || data.UserID == "" {
		return fmt.Errorf("session data and user ID cannot be empty")
	}

	key := sessionKey(token)
	if err := r.cache.SetJSON(ctx, key, data, ttl); err != nil {
		return fmt.Errorf("failed to create session: %w", err)
	}

	userKey := userSessionsKey(data.UserID)
	if err := r.client.client.SAdd(ctx, userKey, token).Err(); err != nil {
		return fmt.Errorf("failed to add token to user sessions: %w", err)
	}

	if err := r.cache.Expire(ctx, userKey, ttl); err != nil {
		return fmt.Errorf("failed to set TTL on user sessions: %w", err)
	}

	return nil
}

func (r *sessionRepository) GetSession(ctx context.Context, token string) (*SessionData, error) {
	if token == "" {
		return nil, fmt.Errorf("token cannot be empty")
	}

	key := sessionKey(token)
	var data SessionData
	if err := r.cache.GetJSON(ctx, key, &data); err != nil {
		return nil, fmt.Errorf("session not found or expired: %w", err)
	}

	return &data, nil
}

func (r *sessionRepository) UpdateSession(ctx context.Context, token string, data *SessionData, ttl time.Duration) error {
	if token == "" {
		return fmt.Errorf("token cannot be empty")
	}
	if data == nil {
		return fmt.Errorf("session data cannot be nil")
	}

	data.LastAccess = time.Now()

	key := sessionKey(token)
	if err := r.cache.SetJSON(ctx, key, data, ttl); err != nil {
		return fmt.Errorf("failed to update session: %w", err)
	}

	return nil
}

func (r *sessionRepository) DeleteSession(ctx context.Context, token string) error {
	if token == "" {
		return fmt.Errorf("token cannot be empty")
	}

	data, err := r.GetSession(ctx, token)
	if err != nil {
		return nil
	}

	key := sessionKey(token)
	if err := r.cache.Delete(ctx, key); err != nil {
		return fmt.Errorf("failed to delete session: %w", err)
	}

	userKey := userSessionsKey(data.UserID)
	if err := r.client.client.SRem(ctx, userKey, token).Err(); err != nil {
		return fmt.Errorf("failed to remove token from user sessions: %w", err)
	}

	return nil
}

func (r *sessionRepository) DeleteUserSessions(ctx context.Context, userID string) error {
	if userID == "" {
		return fmt.Errorf("user ID cannot be empty")
	}

	tokens, err := r.GetUserSessions(ctx, userID)
	if err != nil {
		return fmt.Errorf("failed to get user sessions: %w", err)
	}

	for _, token := range tokens {
		key := sessionKey(token)
		if err := r.cache.Delete(ctx, key); err != nil {
			continue
		}
	}

	userKey := userSessionsKey(userID)
	if err := r.cache.Delete(ctx, userKey); err != nil {
		return fmt.Errorf("failed to delete user sessions set: %w", err)
	}

	return nil
}

func (r *sessionRepository) RefreshSession(ctx context.Context, token string, ttl time.Duration) error {
	if token == "" {
		return fmt.Errorf("token cannot be empty")
	}

	key := sessionKey(token)
	if err := r.cache.Expire(ctx, key, ttl); err != nil {
		return fmt.Errorf("failed to refresh session: %w", err)
	}

	return nil
}

func (r *sessionRepository) SessionExists(ctx context.Context, token string) (bool, error) {
	if token == "" {
		return false, fmt.Errorf("token cannot be empty")
	}

	key := sessionKey(token)
	return r.cache.Exists(ctx, key)
}

func (r *sessionRepository) GetUserSessions(ctx context.Context, userID string) ([]string, error) {
	if userID == "" {
		return nil, fmt.Errorf("user ID cannot be empty")
	}

	userKey := userSessionsKey(userID)
	tokens, err := r.client.client.SMembers(ctx, userKey).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get user sessions: %w", err)
	}

	return tokens, nil
}
