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

test-watch: ## Run tests in watch mode
	find . -name "*.go" | entr -c go test ./...

test-cover: ## Run tests with coverage
	go test -cover ./...

test-verbose: ## Run tests with verbose output
	go test -v ./...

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
-coverage