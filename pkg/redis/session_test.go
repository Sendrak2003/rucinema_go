package redis

import (
	"context"
	"testing"
	"time"
)

func TestSessionRepository_CreateAndGetSession(t *testing.T) {
	client := setupTestClient(t)
	if client == nil {
		return
	}
	defer client.Close()

	sessionRepo := NewSessionRepository(client)
	ctx := context.Background()

	token := "test-token-123"
	data := &SessionData{
		UserID:     "user-123",
		Role:       "user",
		CreatedAt:  time.Now(),
		LastAccess: time.Now(),
		Metadata: map[string]string{
			"ip": "127.0.0.1",
		},
	}
	ttl := 1 * time.Minute

	// Create session
	err := sessionRepo.CreateSession(ctx, token, data, ttl)
	if err != nil {
		t.Fatalf("CreateSession() error = %v", err)
	}

	// Get session
	got, err := sessionRepo.GetSession(ctx, token)
	if err != nil {
		t.Fatalf("GetSession() error = %v", err)
	}

	if got.UserID != data.UserID {
		t.Errorf("GetSession() UserID = %v, want %v", got.UserID, data.UserID)
	}
	if got.Role != data.Role {
		t.Errorf("GetSession() Role = %v, want %v", got.Role, data.Role)
	}
}

func TestSessionRepository_UpdateSession(t *testing.T) {
	client := setupTestClient(t)
	if client == nil {
		return
	}
	defer client.Close()

	sessionRepo := NewSessionRepository(client)
	ctx := context.Background()

	token := "test-token-update"
	data := &SessionData{
		UserID:     "user-123",
		Role:       "user",
		CreatedAt:  time.Now(),
		LastAccess: time.Now(),
	}
	ttl := 1 * time.Minute

	// Create session
	err := sessionRepo.CreateSession(ctx, token, data, ttl)
	if err != nil {
		t.Fatalf("CreateSession() error = %v", err)
	}

	// Update session
	data.Role = "admin"
	err = sessionRepo.UpdateSession(ctx, token, data, ttl)
	if err != nil {
		t.Fatalf("UpdateSession() error = %v", err)
	}

	// Get updated session
	got, err := sessionRepo.GetSession(ctx, token)
	if err != nil {
		t.Fatalf("GetSession() error = %v", err)
	}

	if got.Role != "admin" {
		t.Errorf("GetSession() Role = %v, want admin", got.Role)
	}
}

func TestSessionRepository_DeleteSession(t *testing.T) {
	client := setupTestClient(t)
	if client == nil {
		return
	}
	defer client.Close()

	sessionRepo := NewSessionRepository(client)
	ctx := context.Background()

	token := "test-token-delete"
	data := &SessionData{
		UserID:     "user-123",
		Role:       "user",
		CreatedAt:  time.Now(),
		LastAccess: time.Now(),
	}
	ttl := 1 * time.Minute

	// Create session
	err := sessionRepo.CreateSession(ctx, token, data, ttl)
	if err != nil {
		t.Fatalf("CreateSession() error = %v", err)
	}

	// Delete session
	err = sessionRepo.DeleteSession(ctx, token)
	if err != nil {
		t.Fatalf("DeleteSession() error = %v", err)
	}

	// Verify session is deleted
	exists, err := sessionRepo.SessionExists(ctx, token)
	if err != nil {
		t.Fatalf("SessionExists() error = %v", err)
	}
	if exists {
		t.Error("Session still exists after deletion")
	}
}

func TestSessionRepository_DeleteUserSessions(t *testing.T) {
	client := setupTestClient(t)
	if client == nil {
		return
	}
	defer client.Close()

	sessionRepo := NewSessionRepository(client)
	ctx := context.Background()

	userID := "user-multi-session"
	tokens := []string{"token-1", "token-2", "token-3"}
	ttl := 1 * time.Minute

	// Create multiple sessions for the same user
	for _, token := range tokens {
		data := &SessionData{
			UserID:     userID,
			Role:       "user",
			CreatedAt:  time.Now(),
			LastAccess: time.Now(),
		}
		err := sessionRepo.CreateSession(ctx, token, data, ttl)
		if err != nil {
			t.Fatalf("CreateSession() error = %v", err)
		}
	}

	// Delete all user sessions
	err := sessionRepo.DeleteUserSessions(ctx, userID)
	if err != nil {
		t.Fatalf("DeleteUserSessions() error = %v", err)
	}

	// Verify all sessions are deleted
	for _, token := range tokens {
		exists, err := sessionRepo.SessionExists(ctx, token)
		if err != nil {
			t.Fatalf("SessionExists() error = %v", err)
		}
		if exists {
			t.Errorf("Session %s still exists after user sessions deletion", token)
		}
	}
}

func TestSessionRepository_RefreshSession(t *testing.T) {
	client := setupTestClient(t)
	if client == nil {
		return
	}
	defer client.Close()

	sessionRepo := NewSessionRepository(client)
	ctx := context.Background()

	token := "test-token-refresh"
	data := &SessionData{
		UserID:     "user-123",
		Role:       "user",
		CreatedAt:  time.Now(),
		LastAccess: time.Now(),
	}
	initialTTL := 2 * time.Second
	newTTL := 10 * time.Minute

	// Create session with short TTL
	err := sessionRepo.CreateSession(ctx, token, data, initialTTL)
	if err != nil {
		t.Fatalf("CreateSession() error = %v", err)
	}

	// Refresh session with longer TTL
	err = sessionRepo.RefreshSession(ctx, token, newTTL)
	if err != nil {
		t.Fatalf("RefreshSession() error = %v", err)
	}

	// Wait for initial TTL to expire
	time.Sleep(3 * time.Second)

	// Session should still exist due to refresh
	exists, err := sessionRepo.SessionExists(ctx, token)
	if err != nil {
		t.Fatalf("SessionExists() error = %v", err)
	}
	if !exists {
		t.Error("Session expired despite refresh")
	}
}

func TestSessionRepository_GetUserSessions(t *testing.T) {
	client := setupTestClient(t)
	if client == nil {
		return
	}
	defer client.Close()

	sessionRepo := NewSessionRepository(client)
	ctx := context.Background()

	userID := "user-get-sessions"
	tokens := []string{"token-a", "token-b", "token-c"}
	ttl := 1 * time.Minute

	// Create multiple sessions
	for _, token := range tokens {
		data := &SessionData{
			UserID:     userID,
			Role:       "user",
			CreatedAt:  time.Now(),
			LastAccess: time.Now(),
		}
		err := sessionRepo.CreateSession(ctx, token, data, ttl)
		if err != nil {
			t.Fatalf("CreateSession() error = %v", err)
		}
	}

	// Get user sessions
	gotTokens, err := sessionRepo.GetUserSessions(ctx, userID)
	if err != nil {
		t.Fatalf("GetUserSessions() error = %v", err)
	}

	if len(gotTokens) != len(tokens) {
		t.Errorf("GetUserSessions() returned %d tokens, want %d", len(gotTokens), len(tokens))
	}

	// Verify all tokens are present
	tokenMap := make(map[string]bool)
	for _, token := range gotTokens {
		tokenMap[token] = true
	}

	for _, token := range tokens {
		if !tokenMap[token] {
			t.Errorf("Token %s not found in user sessions", token)
		}
	}
}

func TestSessionRepository_SessionExists(t *testing.T) {
	client := setupTestClient(t)
	if client == nil {
		return
	}
	defer client.Close()

	sessionRepo := NewSessionRepository(client)
	ctx := context.Background()

	token := "test-token-exists"
	data := &SessionData{
		UserID:     "user-123",
		Role:       "user",
		CreatedAt:  time.Now(),
		LastAccess: time.Now(),
	}
	ttl := 1 * time.Minute

	// Check non-existent session
	exists, err := sessionRepo.SessionExists(ctx, token)
	if err != nil {
		t.Fatalf("SessionExists() error = %v", err)
	}
	if exists {
		t.Error("Session exists before being created")
	}

	// Create session
	err = sessionRepo.CreateSession(ctx, token, data, ttl)
	if err != nil {
		t.Fatalf("CreateSession() error = %v", err)
	}

	// Check existent session
	exists, err = sessionRepo.SessionExists(ctx, token)
	if err != nil {
		t.Fatalf("SessionExists() error = %v", err)
	}
	if !exists {
		t.Error("Session doesn't exist after being created")
	}
}
