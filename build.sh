#!/bin/bash

set -e

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Configuration
APP_NAME="hooker"
BUILD_DIR="./bin"
VERSION=$(git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME=$(date -u '+%Y-%m-%d_%H:%M:%S')

echo -e "${GREEN}Building ${APP_NAME}...${NC}"

# Create build directory
mkdir -p ${BUILD_DIR}

# Build for current platform
echo -e "${YELLOW}Building for current platform...${NC}"
go build -ldflags="-s -w -X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME}" \
    -o ${BUILD_DIR}/${APP_NAME} \
    ./cmd/hooker

echo -e "${GREEN}✓ Built: ${BUILD_DIR}/${APP_NAME}${NC}"

# Optional: Build for Linux (useful for deployment)
if [ "$1" == "linux" ]; then
    echo -e "${YELLOW}Building for Linux amd64...${NC}"
    GOOS=linux GOARCH=amd64 go build -ldflags="-s -w -X main.Version=${VERSION} -X main.BuildTime=${BUILD_TIME}" \
        -o ${BUILD_DIR}/${APP_NAME}-linux-amd64 \
        ./cmd/hooker
    echo -e "${GREEN}✓ Built: ${BUILD_DIR}/${APP_NAME}-linux-amd64${NC}"
fi

# Copy example config if config doesn't exist
if [ ! -f "config.yaml" ]; then
    echo -e "${YELLOW}Creating config.yaml from example...${NC}"
    cp config.example.yaml config.yaml
    echo -e "${GREEN}✓ Created config.yaml${NC}"
    echo -e "${YELLOW}⚠ Please edit config.yaml before running the application${NC}"
fi

# Create logs directory
mkdir -p logs

echo -e "${GREEN}Build completed successfully!${NC}"
echo -e "${YELLOW}Run with: ${BUILD_DIR}/${APP_NAME} -config config.yaml${NC}"

