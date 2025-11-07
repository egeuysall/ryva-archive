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

# Database (migrations run automatically on API startup)
db-create-migration: ## Create new migration file (usage: make db-create-migration name=add_users_table)
	@cd apps/api/db/migrations && \
	timestamp=$$(date +%Y%m%d%H%M%S) && \
	touch $${timestamp}_$(name).up.sql $${timestamp}_$(name).down.sql && \
	echo "Created migrations/$${timestamp}_$(name).up.sql and .down.sql"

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
setup-vps: ## Setup VPS directory structure and env template (run on VPS)
	@echo "Setting up VPS directory structure..."
	@mkdir -p /opt/ryva/apps/api
	@if [ ! -f /opt/ryva/apps/api/.env ]; then \
		echo "Creating .env template..."; \
		echo "# Application" > /opt/ryva/apps/api/.env; \
		echo "GO_ENV=production" >> /opt/ryva/apps/api/.env; \
		echo "PORT=8080" >> /opt/ryva/apps/api/.env; \
		echo "" >> /opt/ryva/apps/api/.env; \
		echo "# Supabase" >> /opt/ryva/apps/api/.env; \
		echo "SUPABASE_URL=" >> /opt/ryva/apps/api/.env; \
		echo "SUPABASE_ANON_KEY=" >> /opt/ryva/apps/api/.env; \
		echo "SUPABASE_SERVICE_ROLE_KEY=" >> /opt/ryva/apps/api/.env; \
		echo "DATABASE_URL=" >> /opt/ryva/apps/api/.env; \
		echo "" >> /opt/ryva/apps/api/.env; \
		echo "# JWT" >> /opt/ryva/apps/api/.env; \
		echo "JWT_SECRET=" >> /opt/ryva/apps/api/.env; \
		echo "JWT_EXPIRY=24h" >> /opt/ryva/apps/api/.env; \
		echo "" >> /opt/ryva/apps/api/.env; \
		echo "# Sentry (optional)" >> /opt/ryva/apps/api/.env; \
		echo "SENTRY_DSN=" >> /opt/ryva/apps/api/.env; \
		echo "SENTRY_ENVIRONMENT=production" >> /opt/ryva/apps/api/.env; \
		echo ""; \
		echo "Created .env template at /opt/ryva/apps/api/.env"; \
		echo "IMPORTANT: Edit the file and add your actual credentials:"; \
		echo "   nano /opt/ryva/apps/api/.env"; \
	else \
		echo ".env file already exists at /opt/ryva/apps/api/.env"; \
	fi
	@echo "VPS setup complete!"
	@echo ""
	@echo "Next steps:"
	@echo "  1. Edit .env file: nano /opt/ryva/apps/api/.env"
	@echo "  2. Add your Supabase credentials"
	@echo "  3. Push to master branch to trigger deployment"
