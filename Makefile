.PHONY: help up down restart logs build clean test health backup restore

# Default target
.DEFAULT_GOAL := help

# Colors for output
BLUE := \033[0;34m
GREEN := \033[0;32m
YELLOW := \033[0;33m
RED := \033[0;31m
NC := \033[0m # No Color

help: ## Show this help message
	@echo "$(BLUE)RuCinema Microservices - Docker Management$(NC)"
	@echo ""
	@echo "$(GREEN)Available targets:$(NC)"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(YELLOW)%-20s$(NC) %s\n", $$1, $$2}'
	@echo ""

# =============================================================================
# Docker Compose Operations
# =============================================================================

up: ## Start all services
	@echo "$(BLUE)Starting all services...$(NC)"
	docker-compose up -d
	@echo "$(GREEN)All services started!$(NC)"
	@echo "$(YELLOW)Run 'make logs' to view logs or 'make health' to check status$(NC)"

down: ## Stop all services
	@echo "$(BLUE)Stopping all services...$(NC)"
	docker-compose down
	@echo "$(GREEN)All services stopped!$(NC)"

down-volumes: ## Stop all services and remove volumes (WARNING: deletes all data)
	@echo "$(RED)WARNING: This will delete all data!$(NC)"
	@read -p "Are you sure? [y/N] " -n 1 -r; \
	echo; \
	if [[ $$REPLY =~ ^[Yy]$$ ]]; then \
		docker-compose down -v; \
		echo "$(GREEN)All services stopped and volumes removed!$(NC)"; \
	else \
		echo "$(YELLOW)Operation cancelled$(NC)"; \
	fi

restart: ## Restart all services
	@echo "$(BLUE)Restarting all services...$(NC)"
	docker-compose restart
	@echo "$(GREEN)All services restarted!$(NC)"

restart-service: ## Restart a specific service (usage: make restart-service SERVICE=auth-service)
	@if [ -z "$(SERVICE)" ]; then \
		echo "$(RED)Error: SERVICE not specified$(NC)"; \
		echo "$(YELLOW)Usage: make restart-service SERVICE=auth-service$(NC)"; \
		exit 1; \
	fi
	@echo "$(BLUE)Restarting $(SERVICE)...$(NC)"
	docker-compose restart $(SERVICE)
	@echo "$(GREEN)$(SERVICE) restarted!$(NC)"

# =============================================================================
# Logs and Monitoring
# =============================================================================

logs: ## View logs for all services
	docker-compose logs -f

logs-service: ## View logs for a specific service (usage: make logs-service SERVICE=auth-service)
	@if [ -z "$(SERVICE)" ]; then \
		echo "$(RED)Error: SERVICE not specified$(NC)"; \
		echo "$(YELLOW)Usage: make logs-service SERVICE=auth-service$(NC)"; \
		exit 1; \
	fi
	docker-compose logs -f $(SERVICE)

logs-gateway: ## View API Gateway logs
	docker-compose logs -f api-gateway

logs-auth: ## View Auth Service logs
	docker-compose logs -f auth-service

logs-cinema: ## View Cinema Service logs
	docker-compose logs -f cinema-service

logs-rating: ## View Rating Service logs
	docker-compose logs -f rating-service

logs-user: ## View User Service logs
	docker-compose logs -f user-service

logs-redis: ## View Redis logs
	docker-compose logs -f redis

logs-postgres: ## View all PostgreSQL logs
	docker-compose logs -f postgres-auth postgres-cinema postgres-rating postgres-user

# =============================================================================
# Health Checks and Status
# =============================================================================

health: ## Check health status of all services
	@echo "$(BLUE)Checking service health...$(NC)"
	@docker-compose ps
	@echo ""
	@echo "$(BLUE)Detailed health status:$(NC)"
	@for service in api-gateway auth-service cinema-service rating-service user-service; do \
		status=$$(docker inspect --format='{{.State.Health.Status}}' rucinema-$$service 2>/dev/null || echo "not running"); \
		if [ "$$status" = "healthy" ]; then \
			echo "  $(GREEN)✓$(NC) $$service: $$status"; \
		elif [ "$$status" = "not running" ]; then \
			echo "  $(RED)✗$(NC) $$service: $$status"; \
		else \
			echo "  $(YELLOW)⚠$(NC) $$service: $$status"; \
		fi; \
	done

ps: ## Show status of all containers
	docker-compose ps

# =============================================================================
# Build Operations
# =============================================================================

build: ## Build all services
	@echo "$(BLUE)Building all services...$(NC)"
	docker-compose build
	@echo "$(GREEN)All services built!$(NC)"

build-nocache: ## Build all services without cache
	@echo "$(BLUE)Building all services without cache...$(NC)"
	docker-compose build --no-cache
	@echo "$(GREEN)All services built!$(NC)"

build-service: ## Build a specific service (usage: make build-service SERVICE=auth-service)
	@if [ -z "$(SERVICE)" ]; then \
		echo "$(RED)Error: SERVICE not specified$(NC)"; \
		echo "$(YELLOW)Usage: make build-service SERVICE=auth-service$(NC)"; \
		exit 1; \
	fi
	@echo "$(BLUE)Building $(SERVICE)...$(NC)"
	docker-compose build $(SERVICE)
	@echo "$(GREEN)$(SERVICE) built!$(NC)"

rebuild: ## Rebuild and restart all services
	@echo "$(BLUE)Rebuilding and restarting all services...$(NC)"
	docker-compose up -d --build
	@echo "$(GREEN)All services rebuilt and restarted!$(NC)"

# =============================================================================
# Database Operations
# =============================================================================

db-auth: ## Connect to Auth database
	docker exec -it rucinema-postgres-auth psql -U rucinema_auth_user -d rucinema_auth

db-cinema: ## Connect to Cinema database
	docker exec -it rucinema-postgres-cinema psql -U rucinema_cinema_user -d rucinema_cinema

db-rating: ## Connect to Rating database
	docker exec -it rucinema-postgres-rating psql -U rucinema_rating_user -d rucinema_rating

db-user: ## Connect to User database
	docker exec -it rucinema-postgres-user psql -U rucinema_user_user -d rucinema_user

redis-cli: ## Connect to Redis CLI
	docker exec -it rucinema-redis redis-cli

# =============================================================================
# Backup and Restore
# =============================================================================

backup: ## Backup all databases and Redis
	@echo "$(BLUE)Creating backups...$(NC)"
	@mkdir -p backups
	@echo "$(YELLOW)Backing up Auth database...$(NC)"
	@docker exec rucinema-postgres-auth pg_dump -U rucinema_auth_user rucinema_auth > backups/auth_$$(date +%Y%m%d_%H%M%S).sql
	@echo "$(YELLOW)Backing up Cinema database...$(NC)"
	@docker exec rucinema-postgres-cinema pg_dump -U rucinema_cinema_user rucinema_cinema > backups/cinema_$$(date +%Y%m%d_%H%M%S).sql
	@echo "$(YELLOW)Backing up Rating database...$(NC)"
	@docker exec rucinema-postgres-rating pg_dump -U rucinema_rating_user rucinema_rating > backups/rating_$$(date +%Y%m%d_%H%M%S).sql
	@echo "$(YELLOW)Backing up User database...$(NC)"
	@docker exec rucinema-postgres-user pg_dump -U rucinema_user_user rucinema_user > backups/user_$$(date +%Y%m%d_%H%M%S).sql
	@echo "$(YELLOW)Backing up Redis data...$(NC)"
	@docker exec rucinema-redis redis-cli SAVE
	@docker cp rucinema-redis:/data/dump.rdb backups/redis_$$(date +%Y%m%d_%H%M%S).rdb
	@echo "$(YELLOW)Backing up uploaded files...$(NC)"
	@docker run --rm -v rucinema-uploads-data:/data -v $$(pwd)/backups:/backup alpine tar czf /backup/uploads_$$(date +%Y%m%d_%H%M%S).tar.gz -C /data .
	@echo "$(GREEN)All backups created in ./backups/$(NC)"

backup-auth: ## Backup Auth database only
	@mkdir -p backups
	@echo "$(BLUE)Backing up Auth database...$(NC)"
	@docker exec rucinema-postgres-auth pg_dump -U rucinema_auth_user rucinema_auth > backups/auth_$$(date +%Y%m%d_%H%M%S).sql
	@echo "$(GREEN)Auth database backed up!$(NC)"

backup-redis: ## Backup Redis data only
	@mkdir -p backups
	@echo "$(BLUE)Backing up Redis data...$(NC)"
	@docker exec rucinema-redis redis-cli SAVE
	@docker cp rucinema-redis:/data/dump.rdb backups/redis_$$(date +%Y%m%d_%H%M%S).rdb
	@echo "$(GREEN)Redis data backed up!$(NC)"

restore-auth: ## Restore Auth database (usage: make restore-auth FILE=backups/auth_20240101_120000.sql)
	@if [ -z "$(FILE)" ]; then \
		echo "$(RED)Error: FILE not specified$(NC)"; \
		echo "$(YELLOW)Usage: make restore-auth FILE=backups/auth_20240101_120000.sql$(NC)"; \
		exit 1; \
	fi
	@echo "$(BLUE)Restoring Auth database from $(FILE)...$(NC)"
	@docker exec -i rucinema-postgres-auth psql -U rucinema_auth_user rucinema_auth < $(FILE)
	@echo "$(GREEN)Auth database restored!$(NC)"

# =============================================================================
# Cleanup Operations
# =============================================================================

clean: ## Remove stopped containers and unused images
	@echo "$(BLUE)Cleaning up Docker resources...$(NC)"
	docker-compose down
	docker system prune -f
	@echo "$(GREEN)Cleanup complete!$(NC)"

clean-all: ## Remove all containers, images, volumes, and networks (WARNING: deletes everything)
	@echo "$(RED)WARNING: This will delete all Docker resources including volumes!$(NC)"
	@read -p "Are you sure? [y/N] " -n 1 -r; \
	echo; \
	if [[ $$REPLY =~ ^[Yy]$$ ]]; then \
		docker-compose down -v; \
		docker system prune -af --volumes; \
		echo "$(GREEN)All Docker resources removed!$(NC)"; \
	else \
		echo "$(YELLOW)Operation cancelled$(NC)"; \
	fi

# =============================================================================
# Testing
# =============================================================================

test: ## Run all tests
	@echo "$(BLUE)Running tests...$(NC)"
	go test ./...
	@echo "$(GREEN)Tests completed!$(NC)"

test-coverage: ## Run tests with coverage
	@echo "$(BLUE)Running tests with coverage...$(NC)"
	go test -cover ./...
	@echo "$(GREEN)Tests completed!$(NC)"

test-integration: ## Run integration tests (requires Docker)
	@echo "$(BLUE)Running integration tests...$(NC)"
	go test -tags=integration ./...
	@echo "$(GREEN)Integration tests completed!$(NC)"

test-property: ## Run property-based tests
	@echo "$(BLUE)Running property-based tests...$(NC)"
	go test -v -run Property ./...
	@echo "$(GREEN)Property tests completed!$(NC)"

# =============================================================================
# Development Helpers
# =============================================================================

shell-gateway: ## Open shell in API Gateway container
	docker exec -it rucinema-api-gateway sh

shell-auth: ## Open shell in Auth Service container
	docker exec -it rucinema-auth-service sh

shell-cinema: ## Open shell in Cinema Service container
	docker exec -it rucinema-cinema-service sh

shell-rating: ## Open shell in Rating Service container
	docker exec -it rucinema-rating-service sh

shell-user: ## Open shell in User Service container
	docker exec -it rucinema-user-service sh

redis-insight: ## Open Redis Insight in browser
	@echo "$(BLUE)Opening Redis Insight...$(NC)"
	@echo "$(YELLOW)Redis Insight URL: http://localhost:8001$(NC)"
	@command -v xdg-open > /dev/null && xdg-open http://localhost:8001 || \
	 command -v open > /dev/null && open http://localhost:8001 || \
	 echo "$(YELLOW)Please open http://localhost:8001 in your browser$(NC)"

swagger: ## Open Swagger documentation in browser
	@echo "$(BLUE)Opening Swagger documentation...$(NC)"
	@echo "$(YELLOW)Swagger URL: http://localhost:8080/swagger$(NC)"
	@command -v xdg-open > /dev/null && xdg-open http://localhost:8080/swagger || \
	 command -v open > /dev/null && open http://localhost:8080/swagger || \
	 echo "$(YELLOW)Please open http://localhost:8080/swagger in your browser$(NC)"

# =============================================================================
# Environment Setup
# =============================================================================

init: ## Initialize environment (copy .env.example to .env)
	@if [ ! -f .env ]; then \
		echo "$(BLUE)Creating .env file from .env.example...$(NC)"; \
		cp .env.example .env; \
		echo "$(GREEN).env file created!$(NC)"; \
		echo "$(YELLOW)Please review and adjust the values in .env$(NC)"; \
	else \
		echo "$(YELLOW).env file already exists$(NC)"; \
	fi

setup: init up ## Complete setup (init + start services)
	@echo "$(GREEN)Setup complete!$(NC)"
	@echo "$(YELLOW)Services are starting up. Run 'make health' to check status.$(NC)"

# =============================================================================
# Proto Generation
# =============================================================================

proto-gen: ## Generate Go code from proto files
	@echo "$(BLUE)Generating Go code from proto files...$(NC)"
	@chmod +x scripts/generate-proto.sh
	@./scripts/generate-proto.sh
	@echo "$(GREEN)Proto generation completed!$(NC)"

proto-install: ## Install protoc and required plugins
	@echo "$(BLUE)Installing protoc plugins...$(NC)"
	go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	@echo "$(GREEN)Protoc plugins installed!$(NC)"
	@echo "$(YELLOW)Make sure protoc is installed on your system$(NC)"
	@echo "$(YELLOW)Visit https://grpc.io/docs/protoc-installation/ for installation instructions$(NC)"

proto-clean: ## Remove generated proto files
	@echo "$(BLUE)Removing generated proto files...$(NC)"
	rm -rf pkg/pb
	@echo "$(GREEN)Generated proto files removed!$(NC)"

# =============================================================================
# Go Module Management
# =============================================================================

deps: ## Download Go dependencies
	@echo "$(BLUE)Downloading Go dependencies...$(NC)"
	go mod download
	@echo "$(GREEN)Dependencies downloaded!$(NC)"

deps-tidy: ## Tidy Go dependencies
	@echo "$(BLUE)Tidying Go dependencies...$(NC)"
	go mod tidy
	@echo "$(GREEN)Dependencies tidied!$(NC)"

deps-vendor: ## Vendor Go dependencies
	@echo "$(BLUE)Vendoring Go dependencies...$(NC)"
	go mod vendor
	@echo "$(GREEN)Dependencies vendored!$(NC)"
