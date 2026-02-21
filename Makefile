.PHONY: build run test lint clean docker-up docker-down migrate-up migrate-down

# ============================================================
# Variables
# ============================================================
APP_NAME     := go-backend
BUILD_DIR    := ./bin
MAIN_PATH    := ./cmd/server
DOCKER_COMPOSE := docker compose -f docker/docker-compose.yml
MIGRATE      := migrate
DB_DSN       := "postgres://$${DB_USER:-postgres}:$${DB_PASSWORD:-postgres}@$${DB_HOST:-localhost}:$${DB_PORT:-5432}/$${DB_NAME:-go_backend}?sslmode=$${DB_SSLMODE:-disable}"

# ============================================================
# Development
# ============================================================
run: ## Run the server locally
	go run $(MAIN_PATH)/main.go

build: ## Build binary
	@mkdir -p $(BUILD_DIR)
	CGO_ENABLED=0 go build -ldflags="-w -s" -o $(BUILD_DIR)/$(APP_NAME) $(MAIN_PATH)

clean: ## Remove build artifacts
	rm -rf $(BUILD_DIR) tmp/

# ============================================================
# Testing
# ============================================================
test: ## Run all tests
	go test -v -race -count=1 ./...

test-cover: ## Run tests with coverage
	go test -v -race -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# ============================================================
# Linting
# ============================================================
lint: ## Run linter
	golangci-lint run ./...

# ============================================================
# Database Migrations
# ============================================================
migrate-up: ## Run all up migrations
	$(MIGRATE) -path=migrations -database $(DB_DSN) up

migrate-down: ## Rollback last migration
	$(MIGRATE) -path=migrations -database $(DB_DSN) down 1

migrate-drop: ## Drop all tables
	$(MIGRATE) -path=migrations -database $(DB_DSN) drop -f

migrate-create: ## Create a new migration (usage: make migrate-create NAME=add_xyz)
	$(MIGRATE) create -ext sql -dir migrations -seq $(NAME)

# ============================================================
# Docker
# ============================================================
docker-up: ## Start all services with Docker Compose
	$(DOCKER_COMPOSE) up --build -d

docker-down: ## Stop all services
	$(DOCKER_COMPOSE) down

docker-logs: ## View service logs
	$(DOCKER_COMPOSE) logs -f

docker-ps: ## View running services
	$(DOCKER_COMPOSE) ps

# ============================================================
# Helpers
# ============================================================
deps: ## Download Go dependencies
	go mod download
	go mod tidy

help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-20s\033[0m %s\n", $$1, $$2}'

.DEFAULT_GOAL := help
