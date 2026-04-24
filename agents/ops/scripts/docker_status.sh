#!/usr/bin/env bash
# Docker status check for Interactive Story App
# Usage: bash docker_status.sh

set -euo pipefail

GREEN='\033[0;32m'
RED='\033[0;31m'
YELLOW='\033[0;33m'
CYAN='\033[0;36m'
NC='\033[0m'

PROJECT_DIR="$(cd "$(dirname "$0")/../../.." && pwd)"

echo -e "${CYAN}========================================${NC}"
echo -e "${CYAN}  Docker Service Status${NC}"
echo -e "${CYAN}========================================${NC}\n"

# Check Docker daemon
if docker info > /dev/null 2>&1; then
    echo -e "Docker daemon: ${GREEN}running${NC}"
else
    echo -e "Docker daemon: ${RED}not running${NC}"
    exit 1
fi

echo ""

# Container status
echo -e "${YELLOW}Container Status:${NC}"
docker-compose -f "$PROJECT_DIR/docker-compose.yml" ps 2>/dev/null || echo "No containers found"

echo ""

# Health checks
echo -e "${YELLOW}Health Checks:${NC}"

# Backend health
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:8080/api/v1/health 2>/dev/null || echo "000")
if [ "$HTTP_CODE" = "200" ]; then
    echo -e "  Backend  (port 8080): ${GREEN}healthy${NC}"
else
    echo -e "  Backend  (port 8080): ${RED}unreachable (HTTP $HTTP_CODE)${NC}"
fi

# Frontend
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:3000/ 2>/dev/null || echo "000")
if [ "$HTTP_CODE" = "200" ]; then
    echo -e "  Frontend (port 3000): ${GREEN}healthy${NC}"
else
    echo -e "  Frontend (port 3000): ${RED}unreachable (HTTP $HTTP_CODE)${NC}"
fi

# MySQL
if docker-compose -f "$PROJECT_DIR/docker-compose.yml" exec -T mysql mysqladmin ping -h localhost --silent 2>/dev/null | grep -q "alive"; then
    echo -e "  MySQL    (port 3306): ${GREEN}healthy${NC}"
else
    echo -e "  MySQL    (port 3306): ${RED}unreachable${NC}"
fi

# Redis
if docker-compose -f "$PROJECT_DIR/docker-compose.yml" exec -T redis redis-cli ping 2>/dev/null | grep -q "PONG"; then
    echo -e "  Redis    (port 6379): ${GREEN}healthy${NC}"
else
    echo -e "  Redis    (port 6379): ${RED}unreachable${NC}"
fi

echo ""
