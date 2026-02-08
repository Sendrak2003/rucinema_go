package redis

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Host     string
	Port     int
	Password string
	DB       int

	PoolSize           int
	MinIdleConns       int
	PoolTimeout        time.Duration
	IdleTimeout        time.Duration
	IdleCheckFrequency time.Duration
	MaxRetries         int

	CacheConfig CacheConfig
}

type CacheConfig struct {
	MovieListTTL    time.Duration
	MovieDetailsTTL time.Duration
	GenresTTL       time.Duration
	CountriesTTL    time.Duration
	ActorsTTL       time.Duration
	DirectorsTTL    time.Duration

	SessionTTL time.Duration
	UploadTTL  time.Duration

	RateLimitTTL time.Duration

	UserLockTTL  time.Duration
	EmailLockTTL time.Duration
	MovieLockTTL time.Duration
}

func LoadConfig(serviceDB int) (*Config, error) {
	port, err := getEnvInt("REDIS_PORT", 6379)
	if err != nil {
		return nil, fmt.Errorf("invalid REDIS_PORT: %w", err)
	}

	poolSize, err := getEnvInt("REDIS_POOL_SIZE", 10)
	if err != nil {
		return nil, fmt.Errorf("invalid REDIS_POOL_SIZE: %w", err)
	}

	minIdleConns, err := getEnvInt("REDIS_MIN_IDLE_CONNS", 2)
	if err != nil {
		return nil, fmt.Errorf("invalid REDIS_MIN_IDLE_CONNS: %w", err)
	}

	maxRetries, err := getEnvInt("REDIS_MAX_RETRIES", 3)
	if err != nil {
		return nil, fmt.Errorf("invalid REDIS_MAX_RETRIES: %w", err)
	}

	poolTimeout, err := getEnvDuration("REDIS_POOL_TIMEOUT", 4*time.Second)
	if err != nil {
		return nil, fmt.Errorf("invalid REDIS_POOL_TIMEOUT: %w", err)
	}

	idleTimeout, err := getEnvDuration("REDIS_IDLE_TIMEOUT", 5*time.Minute)
	if err != nil {
		return nil, fmt.Errorf("invalid REDIS_IDLE_TIMEOUT: %w", err)
	}

	cacheConfig, err := loadCacheConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load cache config: %w", err)
	}

	return &Config{
		Host:               getEnv("REDIS_HOST", "localhost"),
		Port:               port,
		Password:           getEnv("REDIS_PASSWORD", ""),
		DB:                 serviceDB,
		PoolSize:           poolSize,
		MinIdleConns:       minIdleConns,
		PoolTimeout:        poolTimeout,
		IdleTimeout:        idleTimeout,
		IdleCheckFrequency: 1 * time.Minute,
		MaxRetries:         maxRetries,
		CacheConfig:        cacheConfig,
	}, nil
}

func loadCacheConfig() (CacheConfig, error) {
	movieListTTL, err := getEnvDuration("MOVIE_LIST_TTL", 5*time.Minute)
	if err != nil {
		return CacheConfig{}, fmt.Errorf("invalid MOVIE_LIST_TTL: %w", err)
	}

	movieDetailsTTL, err := getEnvDuration("MOVIE_DETAILS_TTL", 10*time.Minute)
	if err != nil {
		return CacheConfig{}, fmt.Errorf("invalid MOVIE_DETAILS_TTL: %w", err)
	}

	genresTTL, err := getEnvDuration("GENRES_TTL", 1*time.Hour)
	if err != nil {
		return CacheConfig{}, fmt.Errorf("invalid GENRES_TTL: %w", err)
	}

	countriesTTL, err := getEnvDuration("COUNTRIES_TTL", 1*time.Hour)
	if err != nil {
		return CacheConfig{}, fmt.Errorf("invalid COUNTRIES_TTL: %w", err)
	}

	actorsTTL, err := getEnvDuration("ACTORS_TTL", 30*time.Minute)
	if err != nil {
		return CacheConfig{}, fmt.Errorf("invalid ACTORS_TTL: %w", err)
	}

	directorsTTL, err := getEnvDuration("DIRECTORS_TTL", 30*time.Minute)
	if err != nil {
		return CacheConfig{}, fmt.Errorf("invalid DIRECTORS_TTL: %w", err)
	}

	sessionTTL, err := getEnvDuration("SESSION_TTL", 24*time.Hour)
	if err != nil {
		return CacheConfig{}, fmt.Errorf("invalid SESSION_TTL: %w", err)
	}

	uploadTTL, err := getEnvDuration("UPLOAD_SESSION_TTL", 1*time.Hour)
	if err != nil {
		return CacheConfig{}, fmt.Errorf("invalid UPLOAD_SESSION_TTL: %w", err)
	}

	userLockTTL, err := getEnvDuration("USER_LOCK_TTL", 30*time.Second)
	if err != nil {
		return CacheConfig{}, fmt.Errorf("invalid USER_LOCK_TTL: %w", err)
	}

	emailLockTTL, err := getEnvDuration("EMAIL_LOCK_TTL", 10*time.Second)
	if err != nil {
		return CacheConfig{}, fmt.Errorf("invalid EMAIL_LOCK_TTL: %w", err)
	}

	movieLockTTL, err := getEnvDuration("MOVIE_LOCK_TTL", 30*time.Second)
	if err != nil {
		return CacheConfig{}, fmt.Errorf("invalid MOVIE_LOCK_TTL: %w", err)
	}

	return CacheConfig{
		MovieListTTL:    movieListTTL,
		MovieDetailsTTL: movieDetailsTTL,
		GenresTTL:       genresTTL,
		CountriesTTL:    countriesTTL,
		ActorsTTL:       actorsTTL,
		DirectorsTTL:    directorsTTL,
		SessionTTL:      sessionTTL,
		UploadTTL:       uploadTTL,
		RateLimitTTL:    1 * time.Hour,
		UserLockTTL:     userLockTTL,
		EmailLockTTL:    emailLockTTL,
		MovieLockTTL:    movieLockTTL,
	}, nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvInt(key string, defaultValue int) (int, error) {
	if value := os.Getenv(key); value != "" {
		return strconv.Atoi(value)
	}
	return defaultValue, nil
}

func getEnvDuration(key string, defaultValue time.Duration) (time.Duration, error) {
	if value := os.Getenv(key); value != "" {
		return time.ParseDuration(value)
	}
	return defaultValue, nil
}

func (c *Config) Address() string {
	return fmt.Sprintf("%s:%d", c.Host, c.Port)
}
