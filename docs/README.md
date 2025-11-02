# Ryva Documentation

Documentation for the Ryva SaaS platform.

## Getting Started

See [Development Guide](./development/README.md) for complete setup instructions.

## Project Structure

```
ryva/
├── apps/
│   ├── web/              # Next.js 16 + React 19 frontend
│   │   ├── src/
│   │   │   ├── app/      # App Router pages
│   │   │   ├── components/
│   │   │   ├── modules/  # Feature modules
│   │   │   └── lib/      # Utilities
│   │   └── __tests__/
│   └── api/              # Go backend API
│       ├── cmd/server/   # Application entry
│       ├── internal/
│       │   ├── modules/  # Feature modules (handlers, services, repos)
│       │   ├── config/   # Configuration
│       │   ├── router/   # HTTP routing
│       │   └── shared/   # Shared utilities
│       ├── db/
│       │   ├── migrations/  # SQL migrations
│       │   └── queries/     # Database queries
│       └── tests/
├── infra/
│   ├── caddy/           # Reverse proxy configuration
│   └── sentry/          # Error tracking setup
├── docs/                # Documentation
└── scripts/             # Utility scripts
```

## Quick Commands

### Makefile (Primary Interface)

```bash
make help            # Show all available commands
make install         # Install dependencies
make dev             # Start both servers with hot reload
make dev-web         # Start only frontend
make dev-api         # Start only backend (with Air)
make build           # Build all applications
make test            # Run all tests
make lint            # Lint all code
make format          # Format all code
make clean           # Clean build artifacts
```

### Frontend-Specific (in apps/web)

```bash
cd apps/web
pnpm run dev         # Start Next.js dev server
pnpm run build       # Build for production
pnpm run lint        # Lint TypeScript/React
pnpm run format      # Format with Prettier
pnpm run type-check  # TypeScript type checking
```

### Backend-Specific (in apps/api)

```bash
cd apps/api
make dev             # Start with Air (hot reload)
make build           # Build binary
make test            # Run tests
make lint            # Run golangci-lint
make format          # Format with gofmt
```

## Architecture

- **Frontend**: Server Components by default, Client Components only when needed
- **Backend**: Clean architecture with modules (handler → service → repository)
- **Database**: PostgreSQL via Supabase, migrations run automatically on startup
- **Hot Reload**: Air for Go, Next.js Fast Refresh for React
- **Type Safety**: Strict TypeScript, no `any` types allowed

## Key Features

- ✅ Makefile-based build system for cross-language orchestration
- ✅ Hot reload for both frontend and backend
- ✅ Automatic database migrations
- ✅ Pre-commit hooks for code quality
- ✅ Docker setup for production
- ✅ CI/CD with GitHub Actions
- ✅ Error tracking with Sentry

## Links

- [Development Guide](./development/README.md) - Complete setup and workflow
- [Main README](../README.md) - Project overview
