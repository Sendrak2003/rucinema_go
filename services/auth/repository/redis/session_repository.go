package redis

import (
	"context"
	"fmt"
	"rucinema/pkg/redis"
	"rucinema/services/auth/domain"
	"time"
)

type sessionRepository struct {
	client *redis.Client
	cache  redis.CacheRepository
}

func NewSessionRepository(client *redis.Client) domain.SessionRepository {
	return &sessionRepository{
		client: client,
		cache:  redis.NewCacheRepository(client),
	}
}

func sessionKey(token string) string {
	return fmt.Sprintf("session:%s", token)
}

func userSessionsKey(userID string) string {
	return fmt.Sprintf("user:sessions:%s", userID)
}

func (r *sessionRepository) CreateSession(ctx context.Context, userID string, token string, ttl time.Duration) error {
	if userID == "" || token == "" {
		return fmt.Errorf("userID and token cannot be empty")
	}

	session := &domain.Session{
		Token:     token,
		UserID:    userID,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(ttl),
	}

	// Save session data
	key := sessionKey(token)
	if err := r.cache.SetJSON(ctx, key, session, ttl); err != nil {
		return fmt.Errorf("failed to save session: %w", err)
	}

	// Add to user sessions set
	userKey := userSessionsKey(userID)
	if err := r.client.GetClient().SAdd(ctx, userKey, token).Err(); err != nil {
		return fmt.Errorf("failed to add token to user sessions: %w", err)
	}

	// Set expiration for the set as well (refreshing it)
	if err := r.client.GetClient().Expire(ctx, userKey, ttl).Err(); err != nil {
		return fmt.Errorf("failed to set TTL for user sessions: %w", err)
	}

	return nil
}

func (r *sessionRepository) GetSession(ctx context.Context, token string) (*domain.Session, error) {
	key := sessionKey(token)
	session := &domain.Session{}
	
	err := r.cache.GetJSON(ctx, key, session)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}

	return session, nil
}

func (r *sessionRepository) DeleteSession(ctx context.Context, token string) error {
	key := sessionKey(token)
	
	// First get the session to know the userID
	session, err := r.GetSession(ctx, token)
	if err != nil {
		// If session not found, it might be already deleted or expired
		// Try to delete the key anyway
		_ = r.cache.Delete(ctx, key)
		return nil
	}

	// Delete the session key
	if err := r.cache.Delete(ctx, key); err != nil {
		return fmt.Errorf("failed to delete session key: %w", err)
	}

	// Remove from user sessions set
	userKey := userSessionsKey(session.UserID)
	if err := r.client.GetClient().SRem(ctx, userKey, token).Err(); err != nil {
		return fmt.Errorf("failed to remove token from user sessions: %w", err)
	}

	return nil
}

func (r *sessionRepository) DeleteUserSessions(ctx context.Context, userID string) error {
	userKey := userSessionsKey(userID)
	
	// Get all tokens
	tokens, err := r.client.GetClient().SMembers(ctx, userKey).Result()
	if err != nil {
		return fmt.Errorf("failed to get user sessions: %w", err)
	}

	// Delete each session
	for _, token := range tokens {
		key := sessionKey(token)
		_ = r.cache.Delete(ctx, key)
	}

	// Delete the user sessions set
	if err := r.client.GetClient().Del(ctx, userKey).Err(); err != nil {
		return fmt.Errorf("failed to delete user sessions set: %w", err)
	}

	return nil
}

func (r *sessionRepository) RefreshSession(ctx context.Context, token string, ttl time.Duration) error {
	key := sessionKey(token)
	
	// Check if session exists
	exists, err := r.cache.Exists(ctx, key)
	if err != nil {
		return fmt.Errorf("failed to check session existence: %w", err)
	}
	if !exists {
		return fmt.Errorf("session not found")
	}

	// Update TTL
	if err := r.cache.Expire(ctx, key, ttl); err != nil {
		return fmt.Errorf("failed to refresh session TTL: %w", err)
	}

	// We also need to update the user sessions set TTL
	// But we need the userID first
	session, err := r.GetSession(ctx, token)
	if err == nil {
		userKey := userSessionsKey(session.UserID)
		_ = r.client.GetClient().Expire(ctx, userKey, ttl)
	}

	return nil
}
