.PHONY: all build test clean help server-build server-run server-test docs

# ============================================================================
# MAIN TARGETS
# ============================================================================

all: build

# Build all applications
build: server-build

# Test all applications
test: server-test

# Clean all build artifacts
clean: server-clean

# ============================================================================
# SERVER TARGETS
# ============================================================================

server-build:
	@echo "Building notification server..."
	@cd apps/server && $(MAKE) build

server-run:
	@echo "Starting notification server..."
	@cd apps/server && $(MAKE) run

server-dev:
	@echo "Starting notification server in dev mode..."
	@cd apps/server && $(MAKE) dev

server-test:
	@echo "Testing notification server..."
	@cd apps/server && $(MAKE) test

server-test-coverage:
	@echo "Testing notification server with coverage..."
	@cd apps/server && $(MAKE) test-coverage

server-clean:
	@cd apps/server && $(MAKE) clean

server-deps:
	@echo "Installing server dependencies..."
	@cd apps/server && $(MAKE) deps

server-lint:
	@echo "Linting server code..."
	@cd apps/server && $(MAKE) lint

# ============================================================================
# DOCKER TARGETS
# ============================================================================

docker-build:
	@echo "Building Docker images..."
	docker build -t websocket-notification-app/server:latest -f deployments/docker/Dockerfile.server .

docker-run:
	@echo "Running Docker containers..."
	docker-compose -f deployments/docker/docker-compose.yml up

docker-down:
	@echo "Stopping Docker containers..."
	docker-compose -f deployments/docker/docker-compose.yml down

# ============================================================================
# DOCUMENTATION
# ============================================================================

docs:
	@echo ""
	@echo "📚 Documentation URLs (start server first with 'make server-run'):"
	@echo ""
	@echo "  Swagger UI:  http://localhost:8080/docs"
	@echo "  ReDoc:       http://localhost:8080/docs/redoc"
	@echo "  OpenAPI:     http://localhost:8080/docs/openapi.yaml"
	@echo ""

# ============================================================================
# UTILITY TARGETS
# ============================================================================

deps: server-deps
	@echo "All dependencies installed!"

lint: server-lint
	@echo "All linting complete!"

fmt:
	@echo "Formatting all code..."
	@cd apps/server && $(MAKE) fmt

# ============================================================================
# HELP
# ============================================================================

help:
	@echo ""
	@echo "╔══════════════════════════════════════════════════════════════════╗"
	@echo "║           WebSocket Notification App - Monorepo                  ║"
	@echo "╚══════════════════════════════════════════════════════════════════╝"
	@echo ""
	@echo "Main Commands:"
	@echo "  make build              - Build all applications"
	@echo "  make test               - Test all applications"
	@echo "  make clean              - Clean all build artifacts"
	@echo "  make deps               - Install all dependencies"
	@echo "  make lint               - Lint all code"
	@echo "  make fmt                - Format all code"
	@echo ""
	@echo "Server Commands:"
	@echo "  make server-build       - Build the notification server"
	@echo "  make server-run         - Run the notification server"
	@echo "  make server-dev         - Run server with hot reload"
	@echo "  make server-test        - Run server tests"
	@echo "  make server-test-coverage - Run server tests with coverage"
	@echo "  make server-deps        - Install server dependencies"
	@echo "  make server-lint        - Lint server code"
	@echo "  make server-clean       - Clean server build artifacts"
	@echo ""
	@echo "Docker Commands:"
	@echo "  make docker-build       - Build Docker images"
	@echo "  make docker-run         - Run with Docker Compose"
	@echo "  make docker-down        - Stop Docker containers"
	@echo ""
	@echo "Documentation:"
	@echo "  make docs               - Show API documentation URLs"
	@echo ""
