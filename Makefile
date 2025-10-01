.PHONY: build run test lint dev dev-down migrate-up migrate-down build-processor run-processor build-alerter run-alerter

# Go variables
BINARY_NAME=log-server
CMD_PATH=./cmd/server
PROCESSOR_BINARY_NAME=log-processor
PROCESSOR_CMD_PATH=./cmd/processor
ALERTER_BINARY_NAME=log-alerter
ALERTER_CMD_PATH=./cmd/alerter

# Docker variables
COMPOSE_FILE=docker-compose.yml

# Migration variables
MIGRATE_PATH=./migrations
# Assumes migrate tool is installed: https://github.com/golang-migrate/migrate
# brew install golang-migrate
MIGRATE_CMD=migrate -path $(MIGRATE_PATH) -database "$(MIGRATE_DATABASE_URL)"

## Build
build:
	@echo "Building $(BINARY_NAME)..."
	@go build -o bin/$(BINARY_NAME) $(CMD_PATH)

build-processor:
	@echo "Building $(PROCESSOR_BINARY_NAME)..."
	@go build -o bin/$(PROCESSOR_BINARY_NAME) $(PROCESSOR_CMD_PATH)

build-alerter:
	@echo "Building $(ALERTER_BINARY_NAME)..."
	@go build -o bin/$(ALERTER_BINARY_NAME) $(ALERTER_CMD_PATH)

## Run
run: build
	@echo "Running $(BINARY_NAME)..."
	@./bin/$(BINARY_NAME)

run-processor: build-processor
	@echo "Running $(PROCESSOR_BINARY_NAME)..."
	@./bin/$(PROCESSOR_BINARY_NAME)

run-alerter: build-alerter
	@echo "Running $(ALERTER_BINARY_NAME)..."
	@./bin/$(ALERTER_BINARY_NAME)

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
	@echo "Starting local development stack..."
	@docker-compose -f $(COMPOSE_FILE) up --build -d

dev-down:
	@echo "Tearing down local development stack..."
	@docker-compose -f $(COMPOSE_FILE) down

## Database Migrations
migrate-up:
	@echo "Applying migrations..."
	@$(MIGRATE_CMD) up

migrate-down:
	@echo "Reverting migrations..."
	@$(MIGRATE_CMD) down

