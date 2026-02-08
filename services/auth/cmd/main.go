package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"

	"rucinema/pkg/redis"
	"rucinema/services/auth/delivery/grpc"
	"rucinema/services/auth/pkg/jwt"
	"rucinema/services/auth/pkg/password"
	"rucinema/services/auth/repository/postgres"
	redisRepo "rucinema/services/auth/repository/redis"
	"rucinema/services/auth/usecase"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

func main() {
	// Загружаем переменные окружения из .env файла
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using default environment variables")
	}

	ctx := context.Background()

	// Конфигурация базы данных
	dbUser := getEnv("AUTH_DB_USER", "postgres")
	dbPassword := getEnv("AUTH_DB_PASSWORD", "postgres")
	dbHost := getEnv("DB_HOST", "localhost") // В .env нет DB_HOST, используем localhost по умолчанию
	dbPort := getEnv("AUTH_DB_PORT", "5432")
	dbName := getEnv("AUTH_DB_NAME", "rucinema_auth")

	dbUrl := fmt.Sprintf("postgres://%s:%s@%s:%s/%s", dbUser, dbPassword, dbHost, dbPort, dbName)

	// Конфигурация Redis
	redisHost := getEnv("REDIS_HOST", "localhost")
	redisPortStr := getEnv("REDIS_PORT", "6379")
	redisPort, _ := strconv.Atoi(redisPortStr)
	redisDBStr := getEnv("AUTH_REDIS_DB", "0")
	redisDB, _ := strconv.Atoi(redisDBStr)
	redisPassword := getEnv("REDIS_PASSWORD", "")

	redisConfig := &redis.Config{
		Host:     redisHost,
		Port:     redisPort,
		Password: redisPassword,
		DB:       redisDB,
	}

	// 1. Инициализация драйверов (БД, Redis)
	dbPool, err := pgxpool.New(ctx, dbUrl)
	if err != nil {
		log.Fatalf("Unable to connect to database: %v", err)
	}
	defer dbPool.Close()

	redisClient, err := redis.NewClient(redisConfig)
	if err != nil {
		log.Fatalf("Unable to connect to redis: %v", err)
	}
	defer redisClient.Close()

	// 2. Инициализация репозиториев (Repository Layer)
	userRepo := postgres.NewUserRepository(dbPool)
	sessionRepo := redisRepo.NewSessionRepository(redisClient)

	// 3. Инициализация вспомогательных сервисов
	passwordService := password.NewBcryptService(10)

	jwtSecret := getEnv("JWT_SECRET", "secret-key")
	jwtExpirationStr := getEnv("JWT_EXPIRATION", "24h")
	jwtExpiration, err := time.ParseDuration(jwtExpirationStr)
	if err != nil {
		jwtExpiration = 24 * time.Hour
	}
	jwtService := jwt.NewJWTService(jwtSecret, jwtExpiration)

	// 4. Инициализация UseCase (внедрение зависимостей)
	authUC := usecase.NewAuthUseCase(
		userRepo,
		sessionRepo,
		passwordService,
		jwtService,
		time.Second*5, // timeout
	)

	// 5. Инициализация Delivery (gRPC handler)
	grpcHandler := grpc.NewAuthHandler(authUC)
	_ = grpcHandler

	log.Println("Auth Service initialized successfully")
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}
