# RuCinema Microservices Platform

A modern microservices-based platform for managing and viewing movies and TV series, built with Go, gRPC, PostgreSQL, and Redis.

## Architecture Overview

RuCinema consists of the following components:

- **API Gateway** (Port 8080): REST API gateway built with Gin framework
- **Auth Service** (Port 50051): gRPC service for authentication and user management
- **Cinema Service** (Port 50052): gRPC service for movies, actors, directors, and reference data
- **Rating Service** (Port 50053): gRPC service for ratings, reviews, and comments
- **User Service** (Port 50054): gRPC service for favorites and download history
- **PostgreSQL**: Four separate databases for each service domain
- **Redis** (Port 6379): Central storage for caching, sessions, rate limiting, pub/sub, and distributed locks
- **Redis Insight** (Port 8001): Redis monitoring and management tool

## Prerequisites

- Docker Engine 20.10+
- Docker Compose 2.0+
- Git

## Quick Start

### 1. Clone the Repository

```bash
git clone <repository-url>
cd rucinema-microservices
```

### 2. Configure Environment Variables

Copy the example environment file and adjust as needed:

```bash
cp .env.example .env
```

For development, the default values in `.env` should work out of the box.

### 3. Start All Services

```bash
docker-compose up -d
```

This will start all services in the correct dependency order:
1. PostgreSQL databases (4 instances)
2. Redis
3. Redis Insight
4. Microservices (Auth, Cinema, Rating, User)
5. API Gateway

### 4. Verify Services are Running

Check the status of all services:

```bash
docker-compose ps
```

All services should show as "healthy" after startup.

### 5. Access the Services

- **API Gateway**: http://localhost:8080
- **Swagger Documentation**: http://localhost:8080/swagger
- **Redis Insight**: http://localhost:8001
- **Health Check**: http://localhost:8080/health

## Service Endpoints

### API Gateway (REST)

- `POST /api/auth/register` - User registration
- `POST /api/auth/login` - User login
- `GET /api/auth/me` - Get current user profile
- `POST /api/auth/logout` - User logout
- `POST /api/auth/upload` - Upload user photo

- `GET /api/movies` - Get all movies
- `GET /api/movies/:id` - Get movie details
- `GET /api/movies/Title/:title` - Get movie by exact title
- `GET /api/movies/ShortInfoMovie/:contentType` - Get movies by content type
- `GET /api/movies/Search/Title/:title` - Search movies by title
- `GET /api/movies/Search/Description/:description` - Search movies by description
- `POST /api/movies` - Create movie (Admin only)
- `PUT /api/movies/:id` - Update movie (Admin only)
- `DELETE /api/movies/:id` - Delete movie (Admin only)

- `POST /api/ratings` - Add rating
- `GET /api/ratings/:movieId` - Get ratings for movie
- `POST /api/reviews` - Add review
- `GET /api/reviews/:movieId` - Get reviews for movie
- `POST /api/comments` - Add comment
- `GET /api/comments/:movieId` - Get comments for movie

- `POST /api/favorites` - Add movie to favorites
- `GET /api/favorites` - Get user's favorite movies
- `DELETE /api/favorites/:movieId` - Remove from favorites
- `POST /api/downloads` - Record movie download
- `GET /api/downloads` - Get download history

### gRPC Services

Each microservice exposes gRPC endpoints on their respective ports:
- Auth Service: `localhost:50051`
- Cinema Service: `localhost:50052`
- Rating Service: `localhost:50053`
- User Service: `localhost:50054`

## Docker Compose Commands

### Start Services

```bash
# Start all services in detached mode
docker-compose up -d

# Start specific service
docker-compose up -d auth-service

# Start with logs
docker-compose up
```

### Stop Services

```bash
# Stop all services
docker-compose down

# Stop and remove volumes (WARNING: deletes all data)
docker-compose down -v
```

### View Logs

```bash
# View logs for all services
docker-compose logs -f

# View logs for specific service
docker-compose logs -f api-gateway
docker-compose logs -f auth-service
docker-compose logs -f redis
```

### Restart Services

```bash
# Restart all services
docker-compose restart

# Restart specific service
docker-compose restart auth-service
```

### Rebuild Services

```bash
# Rebuild all services
docker-compose build

# Rebuild specific service
docker-compose build auth-service

# Rebuild and restart
docker-compose up -d --build
```

## Health Checks

All services include health checks that verify:

### PostgreSQL Databases
- Database is ready to accept connections
- User credentials are valid
- Database exists

### Redis
- Redis server is responding to PING commands
- Connection is established

### Microservices
- gRPC server is running
- Database connection is healthy
- Redis connection is healthy (with fallback)

### API Gateway
- HTTP server is responding
- All gRPC clients are connected

Check health status:

```bash
# Check all services
docker-compose ps

# Check specific service health
docker inspect --format='{{.State.Health.Status}}' rucinema-api-gateway
```

## Data Persistence

The following Docker volumes are created for data persistence:

- `rucinema-postgres-auth-data`: Auth service database
- `rucinema-postgres-cinema-data`: Cinema service database
- `rucinema-postgres-rating-data`: Rating service database
- `rucinema-postgres-user-data`: User service database
- `rucinema-redis-data`: Redis data and AOF files
- `rucinema-uploads-data`: Uploaded files (user photos, movie posters)

### Backup Data

```bash
# Backup PostgreSQL database
docker exec rucinema-postgres-auth pg_dump -U rucinema_auth_user rucinema_auth > backup_auth.sql

# Backup Redis data
docker exec rucinema-redis redis-cli SAVE
docker cp rucinema-redis:/data/dump.rdb ./backup_redis.rdb

# Backup uploaded files
docker run --rm -v rucinema-uploads-data:/data -v $(pwd):/backup alpine tar czf /backup/uploads_backup.tar.gz -C /data .
```

### Restore Data

```bash
# Restore PostgreSQL database
docker exec -i rucinema-postgres-auth psql -U rucinema_auth_user rucinema_auth < backup_auth.sql

# Restore Redis data
docker cp ./backup_redis.rdb rucinema-redis:/data/dump.rdb
docker-compose restart redis

# Restore uploaded files
docker run --rm -v rucinema-uploads-data:/data -v $(pwd):/backup alpine tar xzf /backup/uploads_backup.tar.gz -C /data
```

## Redis Usage Patterns

Redis is used as the central storage for multiple purposes:

### 1. Caching
- Movie lists (TTL: 5 minutes)
- Movie details (TTL: 10 minutes)
- Genres (TTL: 1 hour)
- Countries (TTL: 1 hour)
- Actors and Directors (TTL: 30 minutes)

### 2. Session Management
- JWT sessions (TTL: 24 hours)
- File upload sessions (TTL: 1 hour)

### 3. Rate Limiting
- IP-based rate limiting (100 requests/hour)
- User-based rate limiting (1000 requests/hour)
- Auth endpoint protection (5 requests/minute)

### 4. Pub/Sub Communication
- Movie events (created, updated, deleted)
- User events (registered, updated)
- Rating events (rating added, review added)

### 5. Distributed Locks
- User registration locks (TTL: 30 seconds)
- Email uniqueness locks (TTL: 10 seconds)
- Movie update locks (TTL: 30 seconds)

### Monitor Redis with Redis Insight

Access Redis Insight at http://localhost:8001 to:
- View all keys and their values
- Monitor memory usage
- Analyze slow queries
- View pub/sub channels
- Execute Redis commands

## Environment Variables

### Database Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `AUTH_DB_NAME` | Auth database name | `rucinema_auth` |
| `AUTH_DB_USER` | Auth database user | `rucinema_auth_user` |
| `AUTH_DB_PASSWORD` | Auth database password | `auth_password_dev` |
| `DB_MAX_OPEN_CONNS` | Max open connections | `25` |
| `DB_MAX_IDLE_CONNS` | Max idle connections | `5` |

### Redis Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `REDIS_PORT` | Redis port | `6379` |
| `REDIS_PASSWORD` | Redis password | `` (empty) |
| `REDIS_MAX_MEMORY` | Max memory limit | `256mb` |
| `REDIS_POOL_SIZE` | Connection pool size | `10` |
| `REDIS_MAX_RETRIES` | Max retry attempts | `3` |

### Service Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `GATEWAY_PORT` | API Gateway port | `8080` |
| `AUTH_SERVICE_PORT` | Auth service port | `50051` |
| `CINEMA_SERVICE_PORT` | Cinema service port | `50052` |
| `JWT_SECRET` | JWT signing secret | `dev_jwt_secret...` |
| `JWT_EXPIRATION` | JWT token lifetime | `24h` |

### Cache TTL Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `MOVIE_LIST_TTL` | Movie list cache TTL | `5m` |
| `MOVIE_DETAILS_TTL` | Movie details cache TTL | `10m` |
| `GENRES_TTL` | Genres cache TTL | `1h` |
| `COUNTRIES_TTL` | Countries cache TTL | `1h` |

### Rate Limiting Configuration

| Variable | Description | Default |
|----------|-------------|---------|
| `RATE_LIMIT_ENABLED` | Enable rate limiting | `true` |
| `RATE_LIMIT_IP_REQUESTS` | IP requests limit | `100` |
| `RATE_LIMIT_IP_WINDOW` | IP limit window | `1h` |
| `RATE_LIMIT_AUTH_REQUESTS` | Auth requests limit | `5` |
| `RATE_LIMIT_AUTH_WINDOW` | Auth limit window | `1m` |

See `.env.example` for the complete list of configuration options.

## Troubleshooting

### Services Not Starting

1. Check if ports are already in use:
```bash
# Check if port 8080 is in use
lsof -i :8080

# Check if PostgreSQL ports are in use
lsof -i :5432
lsof -i :5433
```

2. Check service logs:
```bash
docker-compose logs <service-name>
```

3. Verify Docker resources:
```bash
docker system df
docker system prune  # Clean up unused resources
```

### Database Connection Issues

1. Verify database is healthy:
```bash
docker-compose ps postgres-auth
```

2. Check database logs:
```bash
docker-compose logs postgres-auth
```

3. Test database connection:
```bash
docker exec -it rucinema-postgres-auth psql -U rucinema_auth_user -d rucinema_auth
```

### Redis Connection Issues

1. Verify Redis is healthy:
```bash
docker-compose ps redis
```

2. Test Redis connection:
```bash
docker exec -it rucinema-redis redis-cli ping
```

3. Check Redis logs:
```bash
docker-compose logs redis
```

### Service Health Check Failures

1. Check service logs for errors:
```bash
docker-compose logs <service-name>
```

2. Verify dependencies are healthy:
```bash
docker-compose ps
```

3. Restart the service:
```bash
docker-compose restart <service-name>
```

### Redis Fallback Behavior

When Redis is unavailable, services automatically fallback to:
- Direct database queries (instead of cache)
- Stateless JWT validation (instead of session checks)
- Disabled rate limiting (with logging)

Check logs for fallback warnings:
```bash
docker-compose logs | grep "Redis unavailable"
```

## Development

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run property-based tests
go test -v -run Property ./...

# Run integration tests (requires Docker)
go test -tags=integration ./...
```

### Building Services Locally

```bash
# Build all services
docker-compose build

# Build specific service
docker-compose build auth-service

# Build without cache
docker-compose build --no-cache
```

### Accessing Service Containers

```bash
# Access API Gateway container
docker exec -it rucinema-api-gateway sh

# Access Auth Service container
docker exec -it rucinema-auth-service sh

# Access PostgreSQL container
docker exec -it rucinema-postgres-auth psql -U rucinema_auth_user -d rucinema_auth

# Access Redis container
docker exec -it rucinema-redis redis-cli
```

## Production Deployment

For production deployment, make sure to:

1. **Change all default passwords** in `.env`
2. **Use strong JWT secret** (generate with `openssl rand -base64 32`)
3. **Enable SSL/TLS** for PostgreSQL connections
4. **Set Redis password** for security
5. **Configure Redis Sentinel or Cluster** for high availability
6. **Use external volumes** for data persistence
7. **Set up monitoring** and alerting
8. **Configure backup strategy** for databases
9. **Review and adjust rate limits** based on traffic
10. **Disable Swagger** in production (`SWAGGER_ENABLED=false`)

## Architecture Principles

### Clean Architecture
- **Domain Layer**: Business entities without external dependencies
- **UseCase Layer**: Business logic and orchestration
- **Repository Layer**: Data access and external services
- **Delivery Layer**: gRPC/REST handlers and protocol adapters

### SOLID Principles
- **Single Responsibility**: Each component has one reason to change
- **Open/Closed**: Open for extension, closed for modification
- **Liskov Substitution**: Interfaces are interchangeable with implementations
- **Interface Segregation**: Clients depend only on interfaces they use
- **Dependency Inversion**: High-level modules depend on abstractions

### Redis-Centric Design
- Redis as central storage for all cross-cutting concerns
- Graceful degradation when Redis is unavailable
- Comprehensive fallback mechanisms
- Pub/sub for inter-service communication

## License

[Your License Here]

## Contributing

[Your Contributing Guidelines Here]

## Support

For issues and questions, please open an issue on GitHub.
