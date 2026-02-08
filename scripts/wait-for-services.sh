#!/bin/bash

# Wait for all RuCinema services to be healthy
# This script is useful for CI/CD pipelines and automated testing

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Configuration
MAX_WAIT_TIME=${MAX_WAIT_TIME:-300}  # Maximum wait time in seconds (5 minutes)
CHECK_INTERVAL=${CHECK_INTERVAL:-5}   # Check interval in seconds

# Services to wait for
SERVICES=(
    "rucinema-postgres-auth"
    "rucinema-postgres-cinema"
    "rucinema-postgres-rating"
    "rucinema-postgres-user"
    "rucinema-redis"
    "rucinema-auth-service"
    "rucinema-cinema-service"
    "rucinema-rating-service"
    "rucinema-user-service"
    "rucinema-api-gateway"
)

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}Waiting for RuCinema services to be ready${NC}"
echo -e "${BLUE}========================================${NC}"
echo ""
echo -e "${YELLOW}Maximum wait time: ${MAX_WAIT_TIME} seconds${NC}"
echo -e "${YELLOW}Check interval: ${CHECK_INTERVAL} seconds${NC}"
echo ""

# Function to check if a container is healthy
is_container_healthy() {
    local container=$1
    local health_status=$(docker inspect --format='{{.State.Health.Status}}' "$container" 2>/dev/null || echo "no-healthcheck")
    
    if [ "$health_status" = "healthy" ]; then
        return 0
    elif [ "$health_status" = "no-healthcheck" ]; then
        # For containers without health check, check if they're running
        if docker ps --format '{{.Names}}' | grep -q "^${container}$"; then
            return 0
        fi
    fi
    
    return 1
}

# Function to wait for a single service
wait_for_service() {
    local container=$1
    local elapsed=0
    
    echo -e "${YELLOW}Waiting for ${container}...${NC}"
    
    while [ $elapsed -lt $MAX_WAIT_TIME ]; do
        if is_container_healthy "$container"; then
            echo -e "${GREEN}✓ ${container} is ready${NC}"
            return 0
        fi
        
        sleep $CHECK_INTERVAL
        elapsed=$((elapsed + CHECK_INTERVAL))
        
        # Show progress
        if [ $((elapsed % 30)) -eq 0 ]; then
            echo -e "${YELLOW}  Still waiting... (${elapsed}s elapsed)${NC}"
        fi
    done
    
    echo -e "${RED}✗ ${container} did not become healthy within ${MAX_WAIT_TIME} seconds${NC}"
    return 1
}

# Wait for each service
all_ready=true

for service in "${SERVICES[@]}"; do
    if ! wait_for_service "$service"; then
        all_ready=false
        
        # Show logs for failed service
        echo -e "${YELLOW}Last 20 lines of logs for ${service}:${NC}"
        docker logs --tail 20 "$service" 2>&1 || true
        echo ""
    fi
done

echo ""
echo -e "${BLUE}========================================${NC}"

if [ "$all_ready" = true ]; then
    echo -e "${GREEN}✓ All services are ready!${NC}"
    echo -e "${BLUE}========================================${NC}"
    echo ""
    echo -e "${GREEN}You can now access:${NC}"
    echo -e "  ${BLUE}API Gateway:${NC} http://localhost:8080"
    echo -e "  ${BLUE}Swagger:${NC} http://localhost:8080/swagger"
    echo -e "  ${BLUE}Redis Insight:${NC} http://localhost:8001"
    echo ""
    exit 0
else
    echo -e "${RED}✗ Some services failed to become ready${NC}"
    echo -e "${BLUE}========================================${NC}"
    echo ""
    echo -e "${YELLOW}Troubleshooting:${NC}"
    echo -e "  1. Check logs: ${BLUE}docker-compose logs <service-name>${NC}"
    echo -e "  2. Check status: ${BLUE}docker-compose ps${NC}"
    echo -e "  3. Restart: ${BLUE}docker-compose restart${NC}"
    echo ""
    exit 1
fi
