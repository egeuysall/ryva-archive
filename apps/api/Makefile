.PHONY: help dev build test test-watch test-cover lint format clean migrate-up migrate-down migrate-create migrate-force

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

dev: ## Start development server with Air (hot reload)
	air

build: ## Build production binary
	go build -o bin/server cmd/server/main.go

test: ## Run all tests
	go test ./...

test-unit: ## Run unit tests only
	go test ./tests/unit/...

test-integration: ## Run integration tests only
	go test ./tests/integration/...

test-e2e: ## Run E2E tests only
	go test ./tests/e2e/...

test-short: ## Run tests in short mode (skip E2E)
	go test -short ./...

test-watch: ## Run tests in watch mode
	find . -name "*.go" | entr -c go test ./...

test-cover: ## Run tests with coverage
	go test -cover ./...

test-coverage: ## Run tests with detailed coverage report
	go test -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated at coverage.html"

test-verbose: ## Run tests with verbose output
	go test -v ./...

mock-gen: ## Generate mocks
	go generate ./...

lint: ## Run linter
	golangci-lint run

format: ## Format code
	gofmt -w -s .

clean: ## Clean build artifacts
	rm -rf bin tmp build-errors.log

deps: ## Download dependencies
	go mod download

tidy: ## Tidy dependencies
	go mod tidy

vet: ## Run go vet
	go vet ./...

seed: ## Seed the database with initial data
	@if [ ! -f .env ]; then \
		echo "Error: .env file not found. Copy .env.example to .env and configure it."; \
		exit 1; \
	fi
	@echo "Seeding database..."
	@set -a && . ./.env && set +a && go run cmd/seed/main.go

test-all: ## Run all tests with coverage
	@echo "Running unit tests..."
	@go test -v ./tests/unit/...
	@echo "\nRunning integration tests..."
	@go test -v ./tests/integration/...
	@echo "\nRunning E2E tests..."
	@go test -v ./tests/e2e/...
	@echo "\nGenerating coverage report..."
	@go test -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report generated at coverage.html"

# Database Migration Commands
migrate-up: ## Run all pending migrations
	@if [ ! -f .env ]; then \
		echo "Error: .env file not found. Copy .env.example to .env and configure it."; \
		exit 1; \
	fi
	@echo "Running migrations..."
	@set -a && . ./.env && set +a && migrate -path db/migrations -database "$$DATABASE_URL" up

migrate-down: ## Rollback last migration
	@if [ ! -f .env ]; then \
		echo "Error: .env file not found. Copy .env.example to .env and configure it."; \
		exit 1; \
	fi
	@echo "Rolling back last migration..."
	@set -a && . ./.env && set +a && migrate -path db/migrations -database "$$DATABASE_URL" down 1

migrate-down-all: ## Rollback all migrations (WARNING: destructive)
	@if [ ! -f .env ]; then \
		echo "Error: .env file not found. Copy .env.example to .env and configure it."; \
		exit 1; \
	fi
	@read -p "Are you sure you want to rollback ALL migrations? [y/N] " -n 1 -r; \
	echo; \
	if [[ $$REPLY =~ ^[Yy]$$ ]]; then \
		set -a && . ./.env && set +a && migrate -path db/migrations -database "$$DATABASE_URL" down -all; \
	fi

migrate-create: ## Create a new migration (usage: make migrate-create name=create_users_table)
	@if [ -z "$(name)" ]; then \
		echo "Error: name is required. Usage: make migrate-create name=create_users_table"; \
		exit 1; \
	fi
	@echo "Creating migration: $(name)"
	migrate create -ext sql -dir db/migrations -seq $(name)

migrate-force: ## Force migration version (usage: make migrate-force version=1)
	@if [ ! -f .env ]; then \
		echo "Error: .env file not found. Copy .env.example to .env and configure it."; \
		exit 1; \
	fi
	@if [ -z "$(version)" ]; then \
		echo "Error: version is required. Usage: make migrate-force version=1"; \
		exit 1; \
	fi
	@set -a && . ./.env && set +a && migrate -path db/migrations -database "$$DATABASE_URL" force $(version)

migrate-version: ## Show current migration version
	@if [ ! -f .env ]; then \
		echo "Error: .env file not found. Copy .env.example to .env and configure it."; \
		exit 1; \
	fi
	@set -a && . ./.env && set +a && migrate -path db/migrations -database "$$DATABASE_URL" version

migrate-status: ## Show migration status
	@if [ ! -f .env ]; then \
		echo "Error: .env file not found. Copy .env.example to .env and configure it."; \
		exit 1; \
	fi
	@echo "Current migration version:"
	@set -a && . ./.env && set +a && migrate -path db/migrations -database "$$DATABASE_URL" version || echo "No migrations applied yet"
