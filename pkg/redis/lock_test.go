package redis

import (
	"context"
	"sync"
	"testing"
	"time"
)

func TestDistributedLockRepository_AcquireAndReleaseLock(t *testing.T) {
	client := setupTestClient(t)
	if client == nil {
		return
	}
	defer client.Close()

	lockRepo := NewDistributedLockRepository(client)
	ctx := context.Background()

	key := "test-lock"
	ttl := 1 * time.Minute

	// Acquire lock
	acquired, err := lockRepo.AcquireLock(ctx, key, ttl)
	if err != nil {
		t.Fatalf("AcquireLock() error = %v", err)
	}
	if !acquired {
		t.Error("Failed to acquire lock")
	}

	// Try to acquire same lock (should fail)
	acquired2, err := lockRepo.AcquireLock(ctx, key, ttl)
	if err != nil {
		t.Fatalf("AcquireLock() second attempt error = %v", err)
	}
	if acquired2 {
		t.Error("Acquired lock that was already held")
	}

	// Release lock
	err = lockRepo.ReleaseLock(ctx, key)
	if err != nil {
		t.Fatalf("ReleaseLock() error = %v", err)
	}

	// Try to acquire again (should succeed)
	acquired3, err := lockRepo.AcquireLock(ctx, key, ttl)
	if err != nil {
		t.Fatalf("AcquireLock() third attempt error = %v", err)
	}
	if !acquired3 {
		t.Error("Failed to acquire lock after release")
	}

	// Clean up
	lockRepo.ReleaseLock(ctx, key)
}

func TestDistributedLockRepository_ExtendLock(t *testing.T) {
	client := setupTestClient(t)
	if client == nil {
		return
	}
	defer client.Close()

	lockRepo := NewDistributedLockRepository(client)
	ctx := context.Background()

	key := "test-lock-extend"
	initialTTL := 2 * time.Second
	extendedTTL := 10 * time.Minute

	// Acquire lock with short TTL
	acquired, err := lockRepo.AcquireLock(ctx, key, initialTTL)
	if err != nil {
		t.Fatalf("AcquireLock() error = %v", err)
	}
	if !acquired {
		t.Fatal("Failed to acquire lock")
	}

	// Extend lock
	err = lockRepo.ExtendLock(ctx, key, extendedTTL)
	if err != nil {
		t.Fatalf("ExtendLock() error = %v", err)
	}

	// Wait for initial TTL to expire
	time.Sleep(3 * time.Second)

	// Lock should still be held
	isLocked, err := lockRepo.IsLocked(ctx, key)
	if err != nil {
		t.Fatalf("IsLocked() error = %v", err)
	}
	if !isLocked {
		t.Error("Lock expired despite extension")
	}

	// Clean up
	lockRepo.ReleaseLock(ctx, key)
}

func TestDistributedLockRepository_IsLocked(t *testing.T) {
	client := setupTestClient(t)
	if client == nil {
		return
	}
	defer client.Close()

	lockRepo := NewDistributedLockRepository(client)
	ctx := context.Background()

	key := "test-lock-check"
	ttl := 1 * time.Minute

	// Check unlocked state
	isLocked, err := lockRepo.IsLocked(ctx, key)
	if err != nil {
		t.Fatalf("IsLocked() error = %v", err)
	}
	if isLocked {
		t.Error("Lock is held before acquisition")
	}

	// Acquire lock
	acquired, err := lockRepo.AcquireLock(ctx, key, ttl)
	if err != nil {
		t.Fatalf("AcquireLock() error = %v", err)
	}
	if !acquired {
		t.Fatal("Failed to acquire lock")
	}

	// Check locked state
	isLocked, err = lockRepo.IsLocked(ctx, key)
	if err != nil {
		t.Fatalf("IsLocked() error = %v", err)
	}
	if !isLocked {
		t.Error("Lock is not held after acquisition")
	}

	// Clean up
	lockRepo.ReleaseLock(ctx, key)
}

func TestDistributedLockRepository_AcquireLockWithRetry(t *testing.T) {
	client := setupTestClient(t)
	if client == nil {
		return
	}
	defer client.Close()

	lockRepo := NewDistributedLockRepository(client)
	ctx := context.Background()

	key := "test-lock-retry"
	ttl := 1 * time.Second
	maxRetries := 3
	retryDelay := 500 * time.Millisecond

	// Acquire lock
	acquired, err := lockRepo.AcquireLock(ctx, key, ttl)
	if err != nil {
		t.Fatalf("AcquireLock() error = %v", err)
	}
	if !acquired {
		t.Fatal("Failed to acquire lock")
	}

	// Try to acquire with retry (should eventually succeed after TTL expires)
	acquired2, err := lockRepo.AcquireLockWithRetry(ctx, key, ttl, maxRetries, retryDelay)
	if err != nil {
		t.Fatalf("AcquireLockWithRetry() error = %v", err)
	}
	if !acquired2 {
		t.Error("Failed to acquire lock with retry")
	}

	// Clean up
	lockRepo.ReleaseLock(ctx, key)
}

func TestDistributedLockRepository_ConcurrentAccess(t *testing.T) {
	client := setupTestClient(t)
	if client == nil {
		return
	}
	defer client.Close()

	lockRepo := NewDistributedLockRepository(client)
	ctx := context.Background()

	key := "test-lock-concurrent"
	ttl := 1 * time.Second
	numGoroutines := 10
	successCount := 0
	var mu sync.Mutex
	var wg sync.WaitGroup

	// Try to acquire lock from multiple goroutines
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			acquired, err := lockRepo.AcquireLock(ctx, key, ttl)
			if err != nil {
				t.Errorf("AcquireLock() error = %v", err)
				return
			}
			if acquired {
				mu.Lock()
				successCount++
				mu.Unlock()
				time.Sleep(100 * time.Millisecond)
				lockRepo.ReleaseLock(ctx, key)
			}
		}()
	}

	wg.Wait()

	// Only one goroutine should have acquired the lock initially
	if successCount != 1 {
		t.Errorf("Expected 1 successful lock acquisition, got %d", successCount)
	}
}

func TestWithLock(t *testing.T) {
	client := setupTestClient(t)
	if client == nil {
		return
	}
	defer client.Close()

	lockRepo := NewDistributedLockRepository(client)
	ctx := context.Background()

	key := "test-with-lock"
	ttl := 1 * time.Minute
	executed := false

	// Execute function with lock
	err := WithLock(ctx, lockRepo, key, ttl, func() error {
		executed = true
		return nil
	})

	if err != nil {
		t.Fatalf("WithLock() error = %v", err)
	}

	if !executed {
		t.Error("Function was not executed")
	}

	// Verify lock is released
	isLocked, err := lockRepo.IsLocked(ctx, key)
	if err != nil {
		t.Fatalf("IsLocked() error = %v", err)
	}
	if isLocked {
		t.Error("Lock was not released after function execution")
	}
}

func TestWithLockRetry(t *testing.T) {
	client := setupTestClient(t)
	if client == nil {
		return
	}
	defer client.Close()

	lockRepo := NewDistributedLockRepository(client)
	ctx := context.Background()

	key := "test-with-lock-retry"
	ttl := 500 * time.Millisecond
	maxRetries := 3
	retryDelay := 200 * time.Millisecond
	executed := false

	// Acquire lock first
	acquired, err := lockRepo.AcquireLock(ctx, key, ttl)
	if err != nil {
		t.Fatalf("AcquireLock() error = %v", err)
	}
	if !acquired {
		t.Fatal("Failed to acquire lock")
	}

	// Try to execute with lock retry (should succeed after initial lock expires)
	err = WithLockRetry(ctx, lockRepo, key, ttl, maxRetries, retryDelay, func() error {
		executed = true
		return nil
	})

	if err != nil {
		t.Fatalf("WithLockRetry() error = %v", err)
	}

	if !executed {
		t.Error("Function was not executed")
	}
}
