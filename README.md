# Ryva

Modern SaaS platform built with Next.js 16, React 19, and Go.

## Quick Start

### Prerequisites

- **Node.js** 20+ & **pnpm** 9+
- **Go** 1.25+
- **Air** (Go hot reload tool)
- **Docker** & **Docker Compose**
- **pre-commit** framework

### Setup

```bash
# Install Air for Go hot reloads
go install github.com/cosmtrek/air@latest

# Install pre-commit
pip install pre-commit  # or: brew install pre-commit

# Clone and setup
git clone https://github.com/egeuysall/ryva.git
cd ryva

# Install dependencies
make install

# Set up git hooks
make pre-commit-install

# Set up environment variables
cp .env.example .env
cp apps/web/.env.example apps/web/.env
cp apps/api/.env.example apps/api/.env
# Edit .env files with your credentials

# Start development (migrations run automatically)
make dev
```

Visit:

- **Frontend**: http://localhost:3000
- **API**: http://localhost:8080

## Stack

- **Frontend**: Next.js 16 (App Router), React 19, Tailwind CSS v4, TypeScript
- **Backend**: Go 1.25+ with Chi/Gorilla router, PostgreSQL
- **Database**: PostgreSQL (Supabase or self-hosted)
- **Proxy**: Caddy
- **Monitoring**: Sentry
- **Hot Reload**: Air (Go) + Next.js Fast Refresh

## Development

### Primary Commands (Makefile)

```bash
make help            # Show all available commands
make dev             # Start both servers with hot reload
make dev-web         # Start only frontend
make dev-api         # Start only backend (with Air)
make build           # Build all applications
make test            # Run all tests
make lint            # Lint all code
make format          # Format all code
make clean           # Clean build artifacts
```

### Frontend-Specific (apps/web)

```bash
cd apps/web
pnpm run dev         # Start Next.js dev server
pnpm run build       # Build for production
pnpm run lint        # Lint TypeScript/React
pnpm run format      # Format with Prettier
pnpm run type-check  # TypeScript type checking
```

### Backend-Specific (apps/api)

```bash
cd apps/api
make dev             # Start with Air (hot reload)
make build           # Build binary
make test            # Run tests
make lint            # Run golangci-lint
make format          # Format with gofmt
```

## Project Structure

```
ryva/
├── apps/
│   ├── web/              # Next.js frontend
│   │   ├── src/
│   │   │   ├── app/      # App Router pages
│   │   │   ├── components/
│   │   │   ├── modules/  # Feature modules
│   │   │   └── lib/      # Utilities
│   │   └── package.json  # Frontend dependencies & scripts
│   └── api/              # Go backend
│       ├── cmd/server/   # Application entry
│       ├── internal/
│       │   ├── modules/  # Feature modules
│       │   ├── config/   # Configuration
│       │   ├── router/   # HTTP routing
│       │   └── shared/   # Shared utilities
│       ├── db/
│       │   ├── migrations/  # SQL migrations
│       │   └── queries/     # Database queries
│       └── Makefile      # Go-specific commands
├── infra/
│   ├── caddy/           # Reverse proxy config
│   └── sentry/          # Error tracking
├── docs/                # Documentation
├── scripts/             # Utility scripts
├── Makefile             # Root orchestration (primary interface)
└── docker-compose.yml   # Container orchestration
```

## Key Features

- ✅ **Makefile-based build system** - Cross-language orchestration
- ✅ **Hot reload** - Both frontend (Next.js) and backend (Air)
- ✅ **Automatic migrations** - Run on API startup
- ✅ **Pre-commit hooks** - Code quality enforcement
- ✅ **Type-safe** - Strict TypeScript, explicit Go types
- ✅ **Modular architecture** - Clean separation of concerns
- ✅ **Docker ready** - Production deployment setup
- ✅ **CI/CD** - GitHub Actions workflows
- ✅ **State Management** - TanStack Query + Zustand
- ✅ **Comprehensive Testing** - Vitest, Playwright, Go testing

## Architecture Principles

### Frontend (Next.js + React)

- Server Components by default
- Client Components (`'use client'`) only for: events, state, browser APIs, hooks
- Strict TypeScript, no `any` types
- Mobile-first responsive design with dark mode
- Type all component props with interfaces

### Backend (Go)

- Clean architecture: handler → service → repository
- Never ignore errors, always return and wrap them
- Use `context.Context` for all database operations
- Keep handlers thin, business logic in services
- Validate all inputs before processing

### State Management

- **TanStack Query** - Server state, caching, data synchronization
- **Zustand** - Client state, UI state, user preferences
- Type-safe stores and hooks
- DevTools integration for debugging

## Database Migrations

Migrations run **automatically** when the API starts.

### Create New Migration

```bash
make db-create-migration name=add_users_table
```

This creates timestamped `.up.sql` and `.down.sql` files in `apps/api/db/migrations/`.

## Testing

Comprehensive testing infrastructure with Vitest, React Testing Library, Playwright, and Go testing.

### Quick Commands

```bash
# Run all tests (frontend + backend)
make test

# Frontend tests
cd apps/web
pnpm test              # Unit & integration tests
pnpm test:watch        # Watch mode
pnpm test:ui           # UI mode
pnpm test:coverage     # With coverage
pnpm test:e2e          # E2E tests (Playwright)

# Backend tests
cd apps/api
make test              # All tests
make test-unit         # Unit tests only
make test-integration  # Integration tests only
make test-e2e          # E2E tests only
make test-coverage     # With coverage report
```

### Test Structure

```
apps/
├── web/__tests__/
│   ├── unit/          # Component & function tests
│   ├── integration/   # Feature integration tests
│   └── e2e/           # End-to-end tests (Playwright)
└── api/tests/
    ├── unit/          # Unit tests with mocks
    ├── integration/   # HTTP handler tests
    └── e2e/           # Complete API flow tests
```

### Documentation

- **[Testing Guide](./docs/TESTING.md)** - Comprehensive guide with examples
- **[Quick Reference](./docs/TESTING_QUICK_REFERENCE.md)** - Commands and patterns
- **[Setup Summary](./docs/TESTING_SETUP_SUMMARY.md)** - What's configured

### Testing Stack

- **Frontend**: Vitest + React Testing Library + Playwright
- **Backend**: Go testing + testify + httptest
- **CI/CD**: GitHub Actions with parallel test execution
- **Coverage**: Automated reports for both frontend and backend

## Docker

```bash
make docker-build     # Build images
make docker-up        # Start containers
make docker-down      # Stop containers
make docker-logs      # View logs
```

## Documentation

- [Development Guide](./docs/development/README.md) - Complete setup and workflow
- [State Management Guide](./docs/STATE_MANAGEMENT.md) - TanStack Query + Zustand
- [Testing Guide](./docs/TESTING.md) - Comprehensive testing documentation
- [Testing Quick Reference](./docs/TESTING_QUICK_REFERENCE.md) - Quick commands and patterns
- [Documentation Index](./docs/README.md) - All documentation

## Contributing

See [CONTRIBUTING.md](./.github/CONTRIBUTING.md) for guidelines.

## License

See [LICENSE](./LICENSE)
