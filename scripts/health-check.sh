#!/bin/bash

# RuCinema Microservices Health Check Script
# This script checks the health of all services and their dependencies

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Service names
SERVICES=(
    "postgres-auth"
    "postgres-cinema"
    "postgres-rating"
    "postgres-user"
    "redis"
    "redis-insight"
    "auth-service"
    "cinema-service"
    "rating-service"
    "user-service"
    "api-gateway"
)

# Container names
CONTAINERS=(
    "rucinema-postgres-auth"
    "rucinema-postgres-cinema"
    "rucinema-postgres-rating"
    "rucinema-postgres-user"
    "rucinema-redis"
    "rucinema-redis-insight"
    "rucinema-auth-service"
    "rucinema-cinema-service"
    "rucinema-rating-service"
    "rucinema-user-service"
    "rucinema-api-gateway"
)

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}RuCinema Microservices Health Check${NC}"
echo -e "${BLUE}========================================${NC}"
echo ""

# Function to check if a container is running
check_container_running() {
    local container=$1
    if docker ps --format '{{.Names}}' | grep -q "^${container}$"; then
        return 0
    else
        return 1
    fi
}

# Function to check container health status
check_container_health() {
    local container=$1
    local health_status=$(docker inspect --format='{{.State.Health.Status}}' "$container" 2>/dev/null || echo "no-healthcheck")
    echo "$health_status"
}

# Function to check if a port is listening
check_port() {
    local host=$1
    local port=$2
    if nc -z "$host" "$port" 2>/dev/null; then
        return 0
    else
        return 1
    fi
}

# Check Docker is running
echo -e "${YELLOW}Checking Docker...${NC}"
if ! docker info > /dev/null 2>&1; then
    echo -e "${RED}✗ Docker is not running${NC}"
    exit 1
fi
echo -e "${GREEN}✓ Docker is running${NC}"
echo ""

# Check each service
echo -e "${YELLOW}Checking services...${NC}"
echo ""

all_healthy=true

for i in "${!SERVICES[@]}"; do
    service="${SERVICES[$i]}"
    container="${CONTAINERS[$i]}"
    
    echo -e "${BLUE}Checking ${service}...${NC}"
    
    # Check if container is running
    if ! check_container_running "$container"; then
        echo -e "${RED}  ✗ Container not running${NC}"
        all_healthy=false
        echo ""
        continue
    fi
    echo -e "${GREEN}  ✓ Container running${NC}"
    
    # Check health status
    health_status=$(check_container_health "$container")
    case "$health_status" in
        "healthy")
            echo -e "${GREEN}  ✓ Health check: healthy${NC}"
            ;;
        "unhealthy")
            echo -e "${RED}  ✗ Health check: unhealthy${NC}"
            all_healthy=false
            ;;
        "starting")
            echo -e "${YELLOW}  ⚠ Health check: starting${NC}"
            all_healthy=false
            ;;
        "no-healthcheck")
            echo -e "${YELLOW}  ⚠ No health check configured${NC}"
            ;;
        *)
            echo -e "${YELLOW}  ⚠ Health check: unknown status${NC}"
            ;;
    esac
    
    echo ""
done

# Check specific service endpoints
echo -e "${YELLOW}Checking service endpoints...${NC}"
echo ""

# Check PostgreSQL databases
echo -e "${BLUE}PostgreSQL Databases:${NC}"
for db in "auth" "cinema" "rating" "user"; do
    port=$((5432 + $(echo "auth cinema rating user" | tr ' ' '\n' | grep -n "^${db}$" | cut -d: -f1) - 1))
    if [ "$db" = "auth" ]; then
        port=5432
    elif [ "$db" = "cinema" ]; then
        port=5433
    elif [ "$db" = "rating" ]; then
        port=5434
    elif [ "$db" = "user" ]; then
        port=5435
    fi
    
    if check_port "localhost" "$port"; then
        echo -e "${GREEN}  ✓ ${db} database (port ${port})${NC}"
    else
        echo -e "${RED}  ✗ ${db} database (port ${port})${NC}"
        all_healthy=false
    fi
done
echo ""

# Check Redis
echo -e "${BLUE}Redis:${NC}"
if check_port "localhost" "6379"; then
    echo -e "${GREEN}  ✓ Redis (port 6379)${NC}"
    
    # Test Redis connection
    if docker exec rucinema-redis redis-cli ping > /dev/null 2>&1; then
        echo -e "${GREEN}  ✓ Redis responding to PING${NC}"
    else
        echo -e "${RED}  ✗ Redis not responding to PING${NC}"
        all_healthy=false
    fi
else
    echo -e "${RED}  ✗ Redis (port 6379)${NC}"
    all_healthy=false
fi
echo ""

# Check Redis Insight
echo -e "${BLUE}Redis Insight:${NC}"
if check_port "localhost" "8001"; then
    echo -e "${GREEN}  ✓ Redis Insight (port 8001)${NC}"
else
    echo -e "${YELLOW}  ⚠ Redis Insight (port 8001) - optional${NC}"
fi
echo ""

# Check gRPC services
echo -e "${BLUE}gRPC Services:${NC}"
for service in "auth:50051" "cinema:50052" "rating:50053" "user:50054"; do
    IFS=':' read -r name port <<< "$service"
    if check_port "localhost" "$port"; then
        echo -e "${GREEN}  ✓ ${name} service (port ${port})${NC}"
    else
        echo -e "${RED}  ✗ ${name} service (port ${port})${NC}"
        all_healthy=false
    fi
done
echo ""

# Check API Gateway
echo -e "${BLUE}API Gateway:${NC}"
if check_port "localhost" "8080"; then
    echo -e "${GREEN}  ✓ API Gateway (port 8080)${NC}"
    
    # Test HTTP endpoint
    if curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/health | grep -q "200"; then
        echo -e "${GREEN}  ✓ Health endpoint responding${NC}"
    else
        echo -e "${YELLOW}  ⚠ Health endpoint not responding (may not be implemented yet)${NC}"
    fi
else
    echo -e "${RED}  ✗ API Gateway (port 8080)${NC}"
    all_healthy=false
fi
echo ""

# Check Docker volumes
echo -e "${YELLOW}Checking Docker volumes...${NC}"
echo ""

VOLUMES=(
    "rucinema-postgres-auth-data"
    "rucinema-postgres-cinema-data"
    "rucinema-postgres-rating-data"
    "rucinema-postgres-user-data"
    "rucinema-redis-data"
    "rucinema-uploads-data"
)

for volume in "${VOLUMES[@]}"; do
    if docker volume inspect "$volume" > /dev/null 2>&1; then
        echo -e "${GREEN}  ✓ ${volume}${NC}"
    else
        echo -e "${RED}  ✗ ${volume}${NC}"
        all_healthy=false
    fi
done
echo ""

# Check Docker network
echo -e "${YELLOW}Checking Docker network...${NC}"
echo ""

if docker network inspect rucinema-network > /dev/null 2>&1; then
    echo -e "${GREEN}  ✓ rucinema-network${NC}"
else
    echo -e "${RED}  ✗ rucinema-network${NC}"
    all_healthy=false
fi
echo ""

# Summary
echo -e "${BLUE}========================================${NC}"
if [ "$all_healthy" = true ]; then
    echo -e "${GREEN}✓ All services are healthy!${NC}"
    echo -e "${BLUE}========================================${NC}"
    exit 0
else
    echo -e "${RED}✗ Some services are not healthy${NC}"
    echo -e "${BLUE}========================================${NC}"
    echo ""
    echo -e "${YELLOW}Troubleshooting tips:${NC}"
    echo -e "  1. Check service logs: ${BLUE}docker-compose logs <service-name>${NC}"
    echo -e "  2. Restart services: ${BLUE}docker-compose restart${NC}"
    echo -e "  3. Rebuild services: ${BLUE}docker-compose up -d --build${NC}"
    echo -e "  4. Check Docker resources: ${BLUE}docker system df${NC}"
    echo ""
    exit 1
fi
