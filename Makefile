.PHONY: build run test lint dev dev-down migrate-up migrate-down build-processor run-processor

# Go variables
BINARY_NAME=log-server
CMD_PATH=./cmd/server
PROCESSOR_BINARY_NAME=log-processor
PROCESSOR_CMD_PATH=./cmd/processor

# Docker variables
COMPOSE_FILE=docker-compose.yml

# Migration variables
MIGRATE_PATH=./migrations
# Assumes migrate tool is installed: https://github.com/golang-migrate/migrate
# brew install golang-migrate
MIGRATE_CMD=migrate -path $(MIGRATE_PATH) -database "$(MIGRATE_DATABASE_URL)"

## Build
build:
	@echo "Building server..."
	@go build -o bin/$(BINARY_NAME) $(CMD_PATH)

build-processor:
	@echo "Building processor..."
	@go build -o bin/$(PROCESSOR_BINARY_NAME) $(PROCESSOR_CMD_PATH)

## Run
run: build
	@echo "Starting server..."
	@./bin/$(BINARY_NAME)

run-processor: build-processor
	@echo "Starting processor..."
	@./bin/$(PROCESSOR_BINARY_NAME)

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
	@docker-compose -f $(COMPOSE_FILE) up --build -d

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

