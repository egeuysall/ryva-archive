.PHONY: help setup-dev setup-dev-auto install dev build test lint format clean docker-build docker-up docker-down migrate-up migrate-down setup-vps

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# Setup
setup-dev: ## Run development environment setup script (interactive)
	@./scripts/setup-dev.sh

setup-dev-auto: ## Run development environment setup script (automatic, no prompts)
	@./scripts/setup-dev.sh --auto

install: ## Install dependencies
	cd apps/web && pnpm install

dev: ## Start development servers with hot reload (Air for Go, Next.js for frontend)
	@trap 'kill 0' INT; cd apps/web && pnpm run dev & cd apps/api && air & wait

dev-web: ## Start only frontend dev server
	cd apps/web && pnpm run dev

dev-api: ## Start only backend dev server with Air
	cd apps/api && air

build: ## Build all applications
	cd apps/web && pnpm run build
	cd apps/api && go build -o bin/server cmd/server/main.go

test: ## Run all tests
	cd apps/web && pnpm run test
	cd apps/api && go test ./...

test-watch: ## Run tests in watch mode
	cd apps/web && pnpm run test:watch

lint: ## Lint all code
	cd apps/web && pnpm run lint
	cd apps/api && golangci-lint run

format: ## Format all code
	cd apps/web && pnpm run format
	cd apps/api && gofmt -w -s .
	prettier --write "*.{json,md}"

type-check: ## Run TypeScript type checking
	cd apps/web && pnpm run type-check

clean: ## Clean build artifacts and dependencies
	rm -rf apps/web/node_modules apps/web/.next apps/web/dist
	rm -rf apps/api/tmp apps/api/bin apps/api/build-errors.log

# Pre-commit
pre-commit-install: ## Install pre-commit hooks
	pre-commit install && pre-commit install --hook-type pre-push && pre-commit install --hook-type commit-msg

pre-commit-run: ## Run pre-commit hooks manually
	pre-commit run --all-files

pre-commit-update: ## Update pre-commit hook versions
	pre-commit autoupdate

# Docker commands
docker-build: ## Build Docker images
	docker-compose build

docker-up: ## Start Docker containers
	docker-compose up -d

docker-down: ## Stop Docker containers
	docker-compose down

docker-logs: ## View Docker logs
	docker-compose logs -f

db-create-migration: ## Create new migration file (usage: make db-create-migration name=add_users_table)
	@cd apps/api/db/migrations && \
	timestamp=$$(date +%Y%m%d%H%M%S) && \
	touch $${timestamp}_$(name).up.sql $${timestamp}_$(name).down.sql && \
	echo "Created migrations/$${timestamp}_$(name).up.sql and .down.sql"

db-migrate-up: ## Run all pending migrations
	cd apps/api && make migrate-up

db-migrate-down: ## Rollback last migration
	cd apps/api && make migrate-down

db-migrate-status: ## Show current migration status
	cd apps/api && make migrate-status

db-migrate-force: ## Force migration version (usage: make db-migrate-force version=1)
	cd apps/api && make migrate-force version=$(version)

db-seed: ## Seed database with initial data
	cd apps/api && make seed

# SQLc commands
sqlc-generate: ## Generate Go code from SQL queries
	cd apps/api && sqlc generate

sqlc-verify: ## Verify SQL queries are valid
	cd apps/api && sqlc verify

# Infrastructure
caddy-reload: ## Reload Caddy configuration
	docker-compose exec caddy caddy reload --config /etc/caddy/Caddyfile

# Go specific commands (or use: cd apps/api && make <target>)
go-test: ## Run Go tests
	cd apps/api && make test

go-test-cover: ## Run Go tests with coverage
	cd apps/api && make test-cover

go-build: ## Build Go binary
	cd apps/api && make build

go-lint: ## Run Go linter
	cd apps/api && make lint

go-format: ## Format Go code
	cd apps/api && make format

# VPS Setup
setup-vps: ## Setup VPS environment file (run on VPS)
	@if [ ! -f ~/ryva/apps/api/.env ]; then \
		echo "Copying .env.example to .env..."; \
		cp ~/ryva/apps/api/.env.example ~/ryva/apps/api/.env; \
		echo "Created .env file at ~/ryva/apps/api/.env"; \
		echo "IMPORTANT: Edit the file and add your actual credentials:"; \
		echo "   nano ~/ryva/apps/api/.env"; \
	else \
		echo ".env file already exists at ~/ryva/apps/api/.env"; \
	fi
	@echo ""
	@echo "Next steps:"
	@echo "  1. Edit .env file: nano ~/ryva/apps/api/.env"
	@echo "  2. Add your Supabase credentials"
	@echo "  3. Push to master branch to trigger deployment"
