# Makefile for Multi-Agent System

.PHONY: help dev build test clean docker-up docker-down

# Default target
help:
	@echo "Multi-Agent System - Makefile"
	@echo ""
	@echo "Available targets:"
	@echo "  dev        - Start development environment"
	@echo "  build      - Build the application"
	@echo "  test       - Run tests"
	@echo "  test-api   - Test API endpoints"
	@echo "  test-llms  - Test LLM fallback system"
	@echo "  setup-http-tests - Setup and info for HTTP tests"
	@echo "  run        - Run the application locally"
	@echo "  docker-up  - Start all services with Docker"
	@echo "  docker-down- Stop all Docker services"
	@echo "  clean      - Clean build artifacts"
	@echo "  deps       - Install/update dependencies"

# Development environment
dev:
	@chmod +x scripts/dev.sh
	@./scripts/dev.sh

# Build application
build:
	@echo "Building application..."
	@mkdir -p bin
	@go build -o bin/multi-agent cmd/api/main.go
	@echo "✅ Build completed: bin/multi-agent"

# Run tests
test:
	@echo "Running Go tests..."
	@go test -v ./...
	@echo "✅ Tests completed"

# Run application locally
run: build
	@echo "Starting application..."
	@./bin/multi-agent

# Test API endpoints
test-api:
	@chmod +x scripts/test.sh
	@./scripts/test.sh

# Test LLM fallbacks
test-llms:
	@chmod +x scripts/test-llms.sh
	@./scripts/test-llms.sh

# Setup HTTP tests
setup-http-tests:
	@chmod +x scripts/setup-http-tests.sh
	@./scripts/setup-http-tests.sh

# Start all services
docker-up:
	@echo "Starting all services..."
	@docker-compose up -d
	@echo "✅ Services started"

# Stop all services
docker-down:
	@echo "Stopping all services..."
	@docker-compose down
	@echo "✅ Services stopped"

# Start only infrastructure for development
infra-up:
	@echo "Starting infrastructure services..."
	@docker-compose -f docker/docker-compose.dev.yml up -d
	@echo "✅ Infrastructure started"

# Stop infrastructure
infra-down:
	@echo "Stopping infrastructure services..."
	@docker-compose -f docker/docker-compose.dev.yml down
	@echo "✅ Infrastructure stopped"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	@rm -rf bin/
	@rm -rf tmp/
	@docker system prune -f
	@echo "✅ Clean completed"

# Install/update dependencies
deps:
	@echo "Installing/updating dependencies..."
	@go mod download
	@go mod tidy
	@go mod verify
	@echo "✅ Dependencies updated"

# Format code
fmt:
	@echo "Formatting Go code..."
	@go fmt ./...
	@echo "✅ Code formatted"

# Lint code (requires golangci-lint)
lint:
	@echo "Running linter..."
	@golangci-lint run || echo "Install golangci-lint for linting"
	@echo "✅ Linting completed"

# View logs
logs:
	@docker-compose logs -f

# Show system status
status:
	@curl -s http://localhost:8080/api/v1/status | jq '.' || echo "API not available"

# Database operations
db-migrate:
	@echo "Database migrations are automatically applied on startup"

db-seed:
	@echo "Sample data is automatically seeded on startup"

# Full development cycle
dev-cycle: clean deps fmt build test
	@echo "✅ Development cycle completed"

# Production build
prod-build:
	@chmod +x scripts/build.sh
	@./scripts/build.sh