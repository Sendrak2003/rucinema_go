package redis

import (
	"context"
	"testing"
	"time"
)

func setupTestClient(t *testing.T) *Client {
	config := &Config{
		Host:         "localhost",
		Port:         6379,
		Password:     "",
		DB:           15, // Use DB 15 for testing
		PoolSize:     10,
		MinIdleConns: 2,
		PoolTimeout:  4 * time.Second,
		IdleTimeout:  5 * time.Minute,
		MaxRetries:   3,
	}

	client, err := NewClient(config)
	if err != nil {
		t.Skipf("Redis not available: %v", err)
		return nil
	}

	// Clean up test database
	ctx := context.Background()
	client.client.FlushDB(ctx)

	return client
}

func TestCacheRepository_SetAndGet(t *testing.T) {
	client := setupTestClient(t)
	if client == nil {
		return
	}
	defer client.Close()

	cache := NewCacheRepository(client)
	ctx := context.Background()

	// Test Set and Get
	key := "test:key"
	value := "test value"
	ttl := 1 * time.Minute

	err := cache.Set(ctx, key, value, ttl)
	if err != nil {
		t.Fatalf("Set() error = %v", err)
	}

	got, err := cache.Get(ctx, key)
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}

	if got != value {
		t.Errorf("Get() = %v, want %v", got, value)
	}
}

func TestCacheRepository_SetJSONAndGetJSON(t *testing.T) {
	client := setupTestClient(t)
	if client == nil {
		return
	}
	defer client.Close()

	cache := NewCacheRepository(client)
	ctx := context.Background()

	type TestData struct {
		Name  string `json:"name"`
		Value int    `json:"value"`
	}

	key := "test:json"
	data := TestData{Name: "test", Value: 42}
	ttl := 1 * time.Minute

	err := cache.SetJSON(ctx, key, data, ttl)
	if err != nil {
		t.Fatalf("SetJSON() error = %v", err)
	}

	var got TestData
	err = cache.GetJSON(ctx, key, &got)
	if err != nil {
		t.Fatalf("GetJSON() error = %v", err)
	}

	if got.Name != data.Name || got.Value != data.Value {
		t.Errorf("GetJSON() = %+v, want %+v", got, data)
	}
}

func TestCacheRepository_Delete(t *testing.T) {
	client := setupTestClient(t)
	if client == nil {
		return
	}
	defer client.Close()

	cache := NewCacheRepository(client)
	ctx := context.Background()

	key := "test:delete"
	value := "test value"
	ttl := 1 * time.Minute

	// Set a value
	err := cache.Set(ctx, key, value, ttl)
	if err != nil {
		t.Fatalf("Set() error = %v", err)
	}

	// Delete the key
	err = cache.Delete(ctx, key)
	if err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	// Verify it's deleted
	exists, err := cache.Exists(ctx, key)
	if err != nil {
		t.Fatalf("Exists() error = %v", err)
	}
	if exists {
		t.Error("Key still exists after deletion")
	}
}

func TestCacheRepository_Exists(t *testing.T) {
	client := setupTestClient(t)
	if client == nil {
		return
	}
	defer client.Close()

	cache := NewCacheRepository(client)
	ctx := context.Background()

	key := "test:exists"
	value := "test value"
	ttl := 1 * time.Minute

	// Check non-existent key
	exists, err := cache.Exists(ctx, key)
	if err != nil {
		t.Fatalf("Exists() error = %v", err)
	}
	if exists {
		t.Error("Key exists before being set")
	}

	// Set a value
	err = cache.Set(ctx, key, value, ttl)
	if err != nil {
		t.Fatalf("Set() error = %v", err)
	}

	// Check existent key
	exists, err = cache.Exists(ctx, key)
	if err != nil {
		t.Fatalf("Exists() error = %v", err)
	}
	if !exists {
		t.Error("Key doesn't exist after being set")
	}
}

func TestCacheRepository_Expire(t *testing.T) {
	client := setupTestClient(t)
	if client == nil {
		return
	}
	defer client.Close()

	cache := NewCacheRepository(client)
	ctx := context.Background()

	key := "test:expire"
	value := "test value"
	initialTTL := 10 * time.Minute
	newTTL := 1 * time.Second

	// Set a value with initial TTL
	err := cache.Set(ctx, key, value, initialTTL)
	if err != nil {
		t.Fatalf("Set() error = %v", err)
	}

	// Update TTL
	err = cache.Expire(ctx, key, newTTL)
	if err != nil {
		t.Fatalf("Expire() error = %v", err)
	}

	// Wait for expiration
	time.Sleep(2 * time.Second)

	// Verify key is expired
	exists, err := cache.Exists(ctx, key)
	if err != nil {
		t.Fatalf("Exists() error = %v", err)
	}
	if exists {
		t.Error("Key still exists after expiration")
	}
}

func TestCacheRepository_GetTTL(t *testing.T) {
	client := setupTestClient(t)
	if client == nil {
		return
	}
	defer client.Close()

	cache := NewCacheRepository(client)
	ctx := context.Background()

	key := "test:ttl"
	value := "test value"
	ttl := 1 * time.Minute

	// Set a value
	err := cache.Set(ctx, key, value, ttl)
	if err != nil {
		t.Fatalf("Set() error = %v", err)
	}

	// Get TTL
	remainingTTL, err := cache.GetTTL(ctx, key)
	if err != nil {
		t.Fatalf("GetTTL() error = %v", err)
	}

	// TTL should be close to what we set (allowing for some delay)
	if remainingTTL < 50*time.Second || remainingTTL > ttl {
		t.Errorf("GetTTL() = %v, want approximately %v", remainingTTL, ttl)
	}
}

func TestCacheRepository_InvalidatePattern(t *testing.T) {
	client := setupTestClient(t)
	if client == nil {
		return
	}
	defer client.Close()

	cache := NewCacheRepository(client)
	ctx := context.Background()

	// Set multiple keys with a pattern
	keys := []string{"test:pattern:1", "test:pattern:2", "test:pattern:3"}
	ttl := 1 * time.Minute

	for _, key := range keys {
		err := cache.Set(ctx, key, "value", ttl)
		if err != nil {
			t.Fatalf("Set() error = %v", err)
		}
	}

	// Invalidate all keys matching pattern
	err := cache.InvalidatePattern(ctx, "test:pattern:*")
	if err != nil {
		t.Fatalf("InvalidatePattern() error = %v", err)
	}

	// Verify all keys are deleted
	for _, key := range keys {
		exists, err := cache.Exists(ctx, key)
		if err != nil {
			t.Fatalf("Exists() error = %v", err)
		}
		if exists {
			t.Errorf("Key %s still exists after pattern invalidation", key)
		}
	}
}
