# Development Guide

Complete setup and development workflow for Ryva.

## Prerequisites

- **Node.js** 20+ and **pnpm** 9+
- **Go** 1.25+
- **Air** (Go hot reload tool)
- **Docker** & **Docker Compose**
- **pre-commit** framework
- **PostgreSQL** (via Supabase or local)

## Initial Setup

### 1. Install Tools

```bash
# Install pnpm (if not already installed)
npm install -g pnpm

# Install Air for Go hot reloads
go install github.com/cosmtrek/air@latest

# Install pre-commit
pip install pre-commit  # or: brew install pre-commit
```

### 2. Clone and Setup Project

```bash
# Clone repository
git clone https://github.com/egeuysall/ryva.git
cd ryva

# Install dependencies
make install

# Set up git hooks
make pre-commit-install

# Copy environment variables
cp .env.example .env
cp apps/web/.env.example apps/web/.env
cp apps/api/.env.example apps/api/.env

# Edit .env files with your credentials
```

### 3. Start Development

```bash
# Start both frontend and backend with hot reload
make dev
```

Visit:

- **Frontend**: http://localhost:3000
- **API**: http://localhost:8080

## Project Structure

```
ryva/
├── apps/
│   ├── web/                    # Next.js frontend
│   │   ├── src/
│   │   │   ├── app/           # App Router (pages, layouts)
│   │   │   ├── components/    # React components
│   │   │   ├── modules/       # Feature modules
│   │   │   ├── lib/           # Utilities and providers
│   │   │   └── styles/        # Global styles
│   │   ├── public/            # Static assets
│   │   ├── __tests__/         # Tests
│   │   └── package.json       # Frontend dependencies & scripts
│   │
│   └── api/                    # Go backend
│       ├── cmd/server/        # Application entry point
│       ├── internal/
│       │   ├── modules/       # Feature modules
│       │   │   └── waitlist/  # Example: handler, service, repo, dto
│       │   ├── config/        # Configuration loading
│       │   ├── router/        # HTTP routing setup
│       │   └── shared/        # Shared utilities
│       │       ├── database/  # DB connection
│       │       ├── errors/    # Error handling
│       │       ├── http/      # HTTP helpers
│       │       ├── logger/    # Logging
│       │       ├── middleware/# HTTP middleware
│       │       └── email/     # Email client
│       ├── db/
│       │   ├── migrations/    # SQL migrations
│       │   └── queries/       # Database queries
│       ├── tests/             # Tests
│       ├── go.mod             # Go dependencies
│       ├── Makefile           # Go-specific commands
│       └── .air.toml          # Air configuration
│
├── infra/
│   ├── caddy/                 # Reverse proxy config
│   └── sentry/                # Error tracking
│
├── docs/                      # Documentation
├── scripts/                   # Utility scripts
├── Makefile                   # Root orchestration
└── docker-compose.yml         # Container orchestration
```

## Development Workflow

### Using Makefile (Recommended)

The root `Makefile` is the primary interface for all development tasks:

```bash
# See all available commands
make help

# Development
make dev              # Start both servers with hot reload
make dev-web          # Start only frontend
make dev-api          # Start only backend with Air

# Building
make build            # Build all applications
make go-build         # Build Go binary only

# Testing
make test             # Run all tests
make test-watch       # Run tests in watch mode
make go-test          # Go tests only
make go-test-cover    # Go tests with coverage

# Code Quality
make lint             # Lint all code
make format           # Format all code
make type-check       # TypeScript type checking

# Database
make db-create-migration name=add_users_table  # Create new migration

# Cleanup
make clean            # Remove build artifacts
```

### Frontend Development (apps/web)

```bash
cd apps/web

# Available npm scripts
pnpm run dev          # Start dev server
pnpm run build        # Build for production
pnpm run start        # Start production server
pnpm run lint         # Lint with ESLint
pnpm run format       # Format with Prettier
pnpm run type-check   # TypeScript type checking
```

**Key Points:**

- Use Server Components by default
- Add `'use client'` only for: events, state, browser APIs, hooks
- Always include `loading.tsx` and `error.tsx`
- Type all component props with interfaces
- Mobile-first responsive design with dark mode

### Backend Development (apps/api)

```bash
cd apps/api

# Available make commands
make dev              # Start with Air (hot reload)
make build            # Build binary
make test             # Run tests
make test-cover       # Run tests with coverage
make lint             # Run golangci-lint
make format           # Format with gofmt
```

**Key Points:**

- Never ignore errors, always return and wrap them
- Use context.Context for all database operations
- Keep handlers thin, business logic in services
- Validate all inputs before processing
- Use transactions for multi-step operations

## Hot Reload

### Frontend (Next.js Fast Refresh)

- Automatically reloads on file changes
- Preserves component state when possible
- Fast refresh for React components

### Backend (Air)

- Watches `.go` files for changes
- Automatically rebuilds and restarts server
- Configuration in `.air.toml`
- Build errors logged to `apps/api/build-errors.log`

## Testing

### Run All Tests

```bash
make test
```

### Frontend Tests

```bash
cd apps/web
pnpm run test         # Run once
pnpm run test:watch   # Watch mode
```

### Backend Tests

```bash
cd apps/api
make test             # Run all tests
make test-verbose     # Verbose output
make test-cover       # With coverage report
make test-watch       # Watch mode (requires entr)
```

## Database Migrations

Migrations run **automatically** when the API starts. No manual migration command needed.

### Create New Migration

```bash
make db-create-migration name=add_users_table
```

This creates two files in `apps/api/db/migrations/`:

- `<timestamp>_add_users_table.up.sql` - Forward migration
- `<timestamp>_add_users_table.down.sql` - Rollback migration

### Migration Format

Migrations are SQL files that run in order by timestamp.

**Example up migration:**

```sql
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_users_email ON users(email);
```

**Example down migration:**

```sql
DROP TABLE IF EXISTS users;
```

## Pre-commit Hooks

Hooks run automatically on `git commit` and `git push`:

### On Commit:

- Trailing whitespace removal
- File formatting (Prettier for TS/JS, gofmt for Go)
- YAML/JSON validation
- TypeScript type checking
- ESLint and golangci-lint

### On Push:

- Go test suite

### Manual Execution:

```bash
make pre-commit-run      # Run all hooks manually
make pre-commit-update   # Update hook versions
```

### Skip Hooks (Not Recommended):

```bash
git commit --no-verify
git push --no-verify
```

## Docker

### Development

```bash
make docker-build     # Build images
make docker-up        # Start containers
make docker-down      # Stop containers
make docker-logs      # View logs
```

### Production

See `docker-compose.yml` for production configuration.

## Environment Variables

### Root `.env`

```bash
# Project-wide settings
NODE_ENV=development
GO_ENV=development
```

### `apps/web/.env`

```bash
NEXT_PUBLIC_API_URL=http://localhost:8080
```

### `apps/api/.env`

```bash
# Server
PORT=8080
ENVIRONMENT=development

# Database
DATABASE_URL=postgresql://user:pass@localhost:5432/ryva

# Email (optional)
SMTP_HOST=
SMTP_PORT=
SMTP_USER=
SMTP_PASS=

# Sentry (optional)
SENTRY_DSN=
```

## Code Style Guidelines

### TypeScript/React

- Strict TypeScript, no `any` type
- Explicit return types for functions
- Server Components by default
- Mobile-first with dark mode variants
- Use Zod for runtime validation

### Go

- Never ignore errors
- Explicit error handling everywhere
- Single responsibility per function
- Use context.Context for all DB operations
- Keep handlers thin, logic in services

### General

- No commented-out code in commits
- No console.logs in production
- Write tests for business logic
- Keep functions small and focused

## Common Issues

### Port Already in Use

```bash
# Kill process on port 3000 (frontend)
lsof -ti:3000 | xargs kill -9

# Kill process on port 8080 (backend)
lsof -ti:8080 | xargs kill -9
```

### Air Not Found

```bash
go install github.com/cosmtrek/air@latest
```

### Database Connection Failed

- Check `DATABASE_URL` in `apps/api/.env`
- Ensure PostgreSQL is running
- Verify credentials

### Pre-commit Hooks Not Running

```bash
make pre-commit-install
```

## Useful Links

- [Next.js Documentation](https://nextjs.org/docs)
- [React 19 Documentation](https://react.dev)
- [Go Documentation](https://go.dev/doc/)
- [Air (Hot Reload)](https://github.com/cosmtrek/air)
- [Chi Router](https://github.com/go-chi/chi) or [Gorilla](https://github.com/gorilla/mux)
- [Tailwind CSS v4](https://tailwindcss.com/docs)
