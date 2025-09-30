#!/bin/bash
set -e

# Integration test script with local PostgreSQL container
# This provides a simple way to run integration tests without complex Kind setup

# Colors
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[0;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

echo -e "${BLUE}Starting CloudShift integration tests (local mode)...${NC}"

# Check for podman
if ! command -v podman &> /dev/null; then
    echo -e "${RED}Podman not found. Please install podman.${NC}"
    exit 1
fi

# Cleanup function
cleanup() {
    echo -e "${BLUE}Cleaning up...${NC}"
    if [[ -n "$API_PID" ]]; then
        kill $API_PID 2>/dev/null || true
    fi
    podman stop cloudshift-integration-postgres 2>/dev/null || true
    podman rm cloudshift-integration-postgres 2>/dev/null || true
}

# Set up cleanup trap
trap cleanup EXIT

# Start PostgreSQL
echo -e "${BLUE}Starting PostgreSQL container...${NC}"
podman run --name cloudshift-integration-postgres \
    -e POSTGRES_DB=cloudshift \
    -e POSTGRES_USER=postgres \
    -e POSTGRES_PASSWORD=changeme \
    -p 5432:5432 \
    -d docker.io/library/postgres:13-alpine

# Wait for PostgreSQL to be ready
echo -e "${BLUE}Waiting for PostgreSQL...${NC}"
timeout 60 bash -c 'until podman exec cloudshift-integration-postgres pg_isready -h localhost -p 5432 >/dev/null 2>&1; do sleep 2; done'

# Set environment variables
export DB_HOST=localhost
export DB_PORT=5432
export DB_USER=postgres
export DB_PASSWORD=changeme
export DB_NAME=cloudshift
export DB_SSLMODE=disable
export LOG_LEVEL=info
export SERVER_HOST=0.0.0.0
export SERVER_PORT=8080

# Start CloudShift API
echo -e "${BLUE}Starting CloudShift API...${NC}"
./bin/cloudshift-api &
API_PID=$!

# Wait for API to be ready
echo -e "${BLUE}Waiting for CloudShift API...${NC}"
timeout 60 bash -c 'until curl -f http://localhost:8080/healthz >/dev/null 2>&1; do sleep 2; done'

# Run integration tests
echo -e "${BLUE}Running integration tests...${NC}"
if go test -v -tags=integration ./test/integration/...; then
    echo -e "${GREEN}✅ Integration tests passed!${NC}"
    exit 0
else
    echo -e "${RED}❌ Integration tests failed!${NC}"
    exit 1
fi