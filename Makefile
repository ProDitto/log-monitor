.PHONY: build run test lint dev dev-down migrate-up migrate-down

# Go variables
BINARY_NAME=log-server
CMD_PATH=./cmd/server

# Docker variables
COMPOSE_FILE=docker-compose.yml

# Migration variables
MIGRATE_PATH=./migrations
# Assumes migrate tool is installed: https://github.com/golang-migrate/migrate
# brew install golang-migrate
MIGRATE_CMD=migrate -path $(MIGRATE_PATH) -database "$(MIGRATE_DATABASE_URL)"

## Build
build:
	@echo "Building binary..."
	@go build -o bin/$(BINARY_NAME) $(CMD_PATH)

## Run
run: build
	@echo "Starting server..."
	@./bin/$(BINARY_NAME)

## Test
test:
	@echo "Running tests..."
	@go test ./...

## Lint
lint:
	@echo "Running linter..."
	@golangci-lint run

## Docker Compose
dev:
	@echo "Starting local development environment..."
	@docker-compose -f $(COMPOSE_FILE) up -d

dev-down:
	@echo "Stopping local development environment..."
	@docker-compose -f $(COMPOSE_FILE) down

## Database Migrations
migrate-up:
	@echo "Applying database migrations..."
	@$(MIGRATE_CMD) up

migrate-down:
	@echo "Reverting database migrations..."
	@$(MIGRATE_CMD) down

