#!/bin/bash

# Initialize RuCinema development environment
# This script sets up the environment for first-time use

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}========================================${NC}"
echo -e "${BLUE}RuCinema Environment Initialization${NC}"
echo -e "${BLUE}========================================${NC}"
echo ""

# Check if Docker is installed
echo -e "${YELLOW}Checking prerequisites...${NC}"
if ! command -v docker &> /dev/null; then
    echo -e "${RED}✗ Docker is not installed${NC}"
    echo -e "${YELLOW}Please install Docker from https://docs.docker.com/get-docker/${NC}"
    exit 1
fi
echo -e "${GREEN}✓ Docker is installed${NC}"

# Check if Docker Compose is installed
if ! command -v docker-compose &> /dev/null; then
    echo -e "${RED}✗ Docker Compose is not installed${NC}"
    echo -e "${YELLOW}Please install Docker Compose from https://docs.docker.com/compose/install/${NC}"
    exit 1
fi
echo -e "${GREEN}✓ Docker Compose is installed${NC}"

# Check if Docker is running
if ! docker info &> /dev/null; then
    echo -e "${RED}✗ Docker is not running${NC}"
    echo -e "${YELLOW}Please start Docker and try again${NC}"
    exit 1
fi
echo -e "${GREEN}✓ Docker is running${NC}"
echo ""

# Create .env file if it doesn't exist
echo -e "${YELLOW}Setting up environment variables...${NC}"
if [ ! -f .env ]; then
    if [ -f .env.example ]; then
        cp .env.example .env
        echo -e "${GREEN}✓ Created .env file from .env.example${NC}"
        echo -e "${YELLOW}⚠ Please review and adjust values in .env if needed${NC}"
    else
        echo -e "${RED}✗ .env.example not found${NC}"
        exit 1
    fi
else
    echo -e "${GREEN}✓ .env file already exists${NC}"
fi
echo ""

# Create necessary directories
echo -e "${YELLOW}Creating directories...${NC}"
mkdir -p backups
mkdir -p logs
echo -e "${GREEN}✓ Directories created${NC}"
echo ""

# Make scripts executable
echo -e "${YELLOW}Making scripts executable...${NC}"
if [ -d scripts ]; then
    chmod +x scripts/*.sh
    echo -e "${GREEN}✓ Scripts are now executable${NC}"
else
    echo -e "${YELLOW}⚠ scripts directory not found${NC}"
fi
echo ""

# Pull Docker images
echo -e "${YELLOW}Pulling Docker images...${NC}"
echo -e "${BLUE}This may take a few minutes on first run...${NC}"
docker-compose pull
echo -e "${GREEN}✓ Docker images pulled${NC}"
echo ""

# Create Docker volumes
echo -e "${YELLOW}Creating Docker volumes...${NC}"
docker volume create rucinema-postgres-auth-data
docker volume create rucinema-postgres-cinema-data
docker volume create rucinema-postgres-rating-data
docker volume create rucinema-postgres-user-data
docker volume create rucinema-redis-data
docker volume create rucinema-uploads-data
echo -e "${GREEN}✓ Docker volumes created${NC}"
echo ""

# Create Docker network
echo -e "${YELLOW}Creating Docker network...${NC}"
docker network create rucinema-network 2>/dev/null || echo -e "${YELLOW}⚠ Network already exists${NC}"
echo -e "${GREEN}✓ Docker network ready${NC}"
echo ""

# Summary
echo -e "${BLUE}========================================${NC}"
echo -e "${GREEN}✓ Environment initialization complete!${NC}"
echo -e "${BLUE}========================================${NC}"
echo ""
echo -e "${GREEN}Next steps:${NC}"
echo -e "  1. Review configuration: ${BLUE}cat .env${NC}"
echo -e "  2. Start services: ${BLUE}docker-compose up -d${NC}"
echo -e "  3. Check health: ${BLUE}./scripts/health-check.sh${NC}"
echo -e "  4. View logs: ${BLUE}docker-compose logs -f${NC}"
echo ""
echo -e "${YELLOW}Or use the Makefile:${NC}"
echo -e "  ${BLUE}make setup${NC}  - Initialize and start services"
echo -e "  ${BLUE}make health${NC} - Check service health"
echo -e "  ${BLUE}make logs${NC}   - View logs"
echo ""
echo -e "${GREEN}For more commands, run: ${BLUE}make help${NC}"
echo ""
