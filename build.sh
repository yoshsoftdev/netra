#!/bin/bash

# Build script untuk production
# Build frontend dan embed ke Go binary
# Usage: ./build.sh [amd64|arm64]
# Default: amd64

set -e

# Parse platform argument
PLATFORM="${1:-amd64}"

# Show help
if [[ "$PLATFORM" == "-h" || "$PLATFORM" == "--help" ]]; then
    echo "Build script for Network Diagnostics Application"
    echo ""
    echo "Usage: ./build.sh [amd64|arm64]"
    echo ""
    echo "Options:"
    echo "  amd64    Build for Linux AMD64 (default)"
    echo "  arm64    Build for Linux ARM64"
    echo ""
    echo "Examples:"
    echo "  ./build.sh        # Build for AMD64"
    echo "  ./build.sh amd64  # Build for AMD64"
    echo "  ./build.sh arm64  # Build for ARM64"
    exit 0
fi

# Validate platform
if [[ "$PLATFORM" != "amd64" && "$PLATFORM" != "arm64" ]]; then
    echo "❌ Error: Invalid platform. Use 'amd64' or 'arm64'"
    echo "Usage: ./build.sh [amd64|arm64]"
    echo "Run './build.sh --help' for more information"
    exit 1
fi

echo "🚀 Building Network Diagnostics Application for Linux ${PLATFORM}..."

# Colors
GREEN='\033[0;32m'
BLUE='\033[0;34m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

# Step 1: Build frontend
echo -e "${BLUE}📦 Building frontend...${NC}"
cd frontend

# Check if pnpm is available, otherwise use npm
if command -v pnpm &> /dev/null; then
    echo "Using pnpm..."
    pnpm install
    pnpm run build
else
    echo "Using npm..."
    npm install
    npm run build
fi

cd ..

# Step 2: Copy frontend/dist to backend/frontend/dist for embedding
echo -e "${BLUE}📋 Copying frontend build to backend for embedding...${NC}"
rm -rf backend/frontend
mkdir -p backend/frontend
cp -r frontend/dist backend/frontend/

# Step 3: Build Go binary with prod tag for target platform
echo -e "${BLUE}🔨 Building Go binary for linux/${PLATFORM} with embedded frontend...${NC}"
cd backend

# Set build variables
export GOOS=linux
export GOARCH=${PLATFORM}
BINARY_NAME="../network-diagnostics-linux-${PLATFORM}"

# Build with prod tag to enable embedding
go build -tags prod -o "${BINARY_NAME}" .

cd ..

echo -e "${GREEN}✅ Build complete!${NC}"
echo -e "${GREEN}Binary: ${BINARY_NAME}${NC}"
echo ""
echo "Run with: ${BINARY_NAME}"

