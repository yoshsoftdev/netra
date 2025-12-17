.PHONY: build build-amd64 build-arm64 dev clean install-frontend

# Default platform
PLATFORM ?= amd64

# Build production binary with embedded frontend (default: amd64)
build: build-$(PLATFORM)

# Build for Linux AMD64
build-amd64:
	@echo "🚀 Building Network Diagnostics Application for Linux amd64..."
	@cd frontend && \
	if command -v pnpm &> /dev/null; then \
		echo "Using pnpm..."; \
		pnpm install && pnpm run build; \
	else \
		echo "Using npm..."; \
		npm install && npm run build; \
	fi
	@echo "📋 Copying frontend build to backend for embedding..."
	@rm -rf backend/frontend && mkdir -p backend/frontend && cp -r frontend/dist backend/frontend/
	@cd backend && \
	GOOS=linux GOARCH=amd64 go build -tags prod -o ../network-diagnostics-linux-amd64 .
	@echo "✅ Build complete! Binary: ./network-diagnostics-linux-amd64"

# Build for Linux ARM64
build-arm64:
	@echo "🚀 Building Network Diagnostics Application for Linux arm64..."
	@cd frontend && \
	if command -v pnpm &> /dev/null; then \
		echo "Using pnpm..."; \
		pnpm install && pnpm run build; \
	else \
		echo "Using npm..."; \
		npm install && npm run build; \
	fi
	@echo "📋 Copying frontend build to backend for embedding..."
	@rm -rf backend/frontend && mkdir -p backend/frontend && cp -r frontend/dist backend/frontend/
	@cd backend && \
	GOOS=linux GOARCH=arm64 go build -tags prod -o ../network-diagnostics-linux-arm64 .
	@echo "✅ Build complete! Binary: ./network-diagnostics-linux-arm64"

# Build both platforms
build-all: build-amd64 build-arm64
	@echo "✅ Build complete for both platforms!"

# Development mode - run backend only (frontend runs separately with vite)
dev-backend:
	@echo "🔧 Starting backend in development mode..."
	@cd backend && go run main.go

# Install frontend dependencies
install-frontend:
	@cd frontend && \
	if command -v pnpm &> /dev/null; then \
		pnpm install; \
	else \
		npm install; \
	fi

# Clean build artifacts
clean:
	@echo "🧹 Cleaning build artifacts..."
	@rm -f network-diagnostics*
	@rm -rf frontend/dist
	@rm -rf backend/frontend
	@rm -rf frontend/node_modules
	@echo "✅ Clean complete"

# Run production binary
run:
	@./network-diagnostics

