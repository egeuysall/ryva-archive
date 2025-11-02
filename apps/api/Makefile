.PHONY: help dev build test test-watch test-cover lint format clean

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
