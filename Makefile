.PHONY: help deps build run mqtt-publish test test-integration lint clean docker-build docker-up docker-down migrate-up migrate-down migrate-create

# Variables
APP_NAME := plant-monitoring
VERSION := 0.1.0
BUILD_DIR := bin
MIGRATIONS_DIR := migrations
DOCKER_COMPOSE_FILE := docker/docker-compose.yml

help: ## Show this help message
	@echo "Usage: make [target]"
	@echo ""
	@echo "Targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

deps: ## Install dependencies
	go mod download
	go mod tidy

build: ## Build the application
	@echo "Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	go build -o $(BUILD_DIR)/$(APP_NAME) cmd/server/main.go
	@echo "Build complete: $(BUILD_DIR)/$(APP_NAME)"

run: ## Run the application
	go run cmd/server/main.go

mqtt-publish: ## Publish test MQTT sensor messages (usage: make mqtt-publish COUNT=5 TOPIC=sensors/<plant-id>)
	go run cmd/mqtt-publisher/main.go -count $(or $(COUNT),1) $(if $(TOPIC),-topic $(TOPIC),)

test: ## Run unit tests
	go test -v -race -coverprofile=coverage.out ./...

test-integration: ## Run integration tests
	go test -v -race -tags=integration ./...

test-coverage: test ## Run tests and show coverage
	go tool cover -html=coverage.out

lint: ## Run linter
	golangci-lint run

fmt: ## Format code
	go fmt ./...
	goimports -w .

vet: ## Run go vet
	go vet ./...

clean: ## Clean build artifacts
	rm -rf $(BUILD_DIR)
	rm -f coverage.out

# Database migrations
migrate-up: ## Run database migrations up
	migrate -path $(MIGRATIONS_DIR) -database "postgres://postgres:postgres@localhost:5432/plant_monitoring?sslmode=disable" up

migrate-down: ## Run database migrations down
	migrate -path $(MIGRATIONS_DIR) -database "postgres://postgres:postgres@localhost:5432/plant_monitoring?sslmode=disable" down

migrate-create: ## Create a new migration file (usage: make migrate-create NAME=create_users_table)
	@if [ -z "$(NAME)" ]; then echo "Error: NAME is required. Usage: make migrate-create NAME=create_users_table"; exit 1; fi
	migrate create -ext sql -dir $(MIGRATIONS_DIR) -seq $(NAME)

# Docker
docker-build: ## Build Docker image
	docker build -t $(APP_NAME):$(VERSION) -f docker/Dockerfile .

docker-up: ## Start Docker Compose services
	docker compose -f $(DOCKER_COMPOSE_FILE) up -d

docker-down: ## Stop Docker Compose services
	docker compose -f $(DOCKER_COMPOSE_FILE) down

docker-logs: ## Show Docker Compose logs
	docker compose -f $(DOCKER_COMPOSE_FILE) logs -f

kill-app: ## Kill the running application (by port)
	@-powershell -NoProfile -Command '8080,9090 | ForEach-Object { (Get-NetTCPConnection -LocalPort $$_ -State Listen -ErrorAction SilentlyContinue).OwningProcess } | Sort-Object -Unique | Where-Object { $$_ -gt 0 } | ForEach-Object { Stop-Process -Id $$_ -Force -ErrorAction SilentlyContinue }'

# Development
dev: docker-up kill-app ## Start development environment
	@echo "Waiting for services to be ready..."
	@powershell -NoProfile -Command "Start-Sleep -Seconds 5"
	@make migrate-up
	@echo "Development environment ready!"
	@make run

dev-down: kill-app docker-down ## Stop development environment

# CI/CD
ci: deps lint test ## Run CI pipeline
	@echo "CI pipeline complete!"

# Install tools
install-tools: ## Install development tools
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install golang.org/x/tools/cmd/goimports@latest
	go install github.com/golang-migrate/migrate/v4/cmd/migrate@latest

.DEFAULT_GOAL := help

