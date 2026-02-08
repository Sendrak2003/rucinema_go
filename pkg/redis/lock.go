package redis

import (
	"context"
	"fmt"
	"time"
)

type DistributedLockRepository interface {
	AcquireLock(ctx context.Context, key string, ttl time.Duration) (bool, error)
	ReleaseLock(ctx context.Context, key string) error
	ExtendLock(ctx context.Context, key string, ttl time.Duration) error
	IsLocked(ctx context.Context, key string) (bool, error)
	AcquireLockWithRetry(ctx context.Context, key string, ttl time.Duration, maxRetries int, retryDelay time.Duration) (bool, error)
}

type distributedLockRepository struct {
	client *Client
	cache  CacheRepository
}

func NewDistributedLockRepository(client *Client) DistributedLockRepository {
	return &distributedLockRepository{
		client: client,
		cache:  NewCacheRepository(client),
	}
}

func lockKey(key string) string {
	return fmt.Sprintf("lock:%s", key)
}

func (r *distributedLockRepository) AcquireLock(ctx context.Context, key string, ttl time.Duration) (bool, error) {
	if key == "" {
		return false, fmt.Errorf("lock key cannot be empty")
	}
	if ttl <= 0 {
		return false, fmt.Errorf("TTL must be positive")
	}

	lockKey := lockKey(key)
	
	acquired, err := r.client.client.SetNX(ctx, lockKey, time.Now().Unix(), ttl).Result()
	if err != nil {
		return false, fmt.Errorf("failed to acquire lock for key %s: %w", key, err)
	}

	return acquired, nil
}

func (r *distributedLockRepository) ReleaseLock(ctx context.Context, key string) error {
	if key == "" {
		return fmt.Errorf("lock key cannot be empty")
	}

	lockKey := lockKey(key)
	
	if err := r.cache.Delete(ctx, lockKey); err != nil {
		return fmt.Errorf("failed to release lock for key %s: %w", key, err)
	}

	return nil
}

func (r *distributedLockRepository) ExtendLock(ctx context.Context, key string, ttl time.Duration) error {
	if key == "" {
		return fmt.Errorf("lock key cannot be empty")
	}
	if ttl <= 0 {
		return fmt.Errorf("TTL must be positive")
	}

	lockKey := lockKey(key)
	
	exists, err := r.cache.Exists(ctx, lockKey)
	if err != nil {
		return fmt.Errorf("failed to check lock existence: %w", err)
	}
	if !exists {
		return fmt.Errorf("lock does not exist for key %s", key)
	}

	if err := r.cache.Expire(ctx, lockKey, ttl); err != nil {
		return fmt.Errorf("failed to extend lock for key %s: %w", key, err)
	}

	return nil
}

func (r *distributedLockRepository) IsLocked(ctx context.Context, key string) (bool, error) {
	if key == "" {
		return false, fmt.Errorf("lock key cannot be empty")
	}

	lockKey := lockKey(key)
	return r.cache.Exists(ctx, lockKey)
}

func (r *distributedLockRepository) AcquireLockWithRetry(ctx context.Context, key string, ttl time.Duration, maxRetries int, retryDelay time.Duration) (bool, error) {
	if key == "" {
		return false, fmt.Errorf("lock key cannot be empty")
	}
	if ttl <= 0 {
		return false, fmt.Errorf("TTL must be positive")
	}
	if maxRetries < 0 {
		return false, fmt.Errorf("max retries cannot be negative")
	}

	for attempt := 0; attempt <= maxRetries; attempt++ {
		acquired, err := r.AcquireLock(ctx, key, ttl)
		if err != nil {
			return false, err
		}

		if acquired {
			return true, nil
		}

		if attempt < maxRetries {
			select {
			case <-ctx.Done():
				return false, ctx.Err()
			case <-time.After(retryDelay):
			}
		}
	}

	return false, nil
}

func WithLock(ctx context.Context, lockRepo DistributedLockRepository, key string, ttl time.Duration, fn func() error) error {
	acquired, err := lockRepo.AcquireLock(ctx, key, ttl)
	if err != nil {
		return fmt.Errorf("failed to acquire lock: %w", err)
	}
	if !acquired {
		return fmt.Errorf("could not acquire lock for key %s", key)
	}

	defer func() {
		if err := lockRepo.ReleaseLock(context.Background(), key); err != nil {
		}
	}()

	return fn()
}

func WithLockRetry(ctx context.Context, lockRepo DistributedLockRepository, key string, ttl time.Duration, maxRetries int, retryDelay time.Duration, fn func() error) error {
	acquired, err := lockRepo.AcquireLockWithRetry(ctx, key, ttl, maxRetries, retryDelay)
	if err != nil {
		return fmt.Errorf("failed to acquire lock: %w", err)
	}
	if !acquired {
		return fmt.Errorf("could not acquire lock for key %s after %d retries", key, maxRetries)
	}

	defer func() {
		if err := lockRepo.ReleaseLock(context.Background(), key); err != nil {
		}
	}()

	return fn()
}
