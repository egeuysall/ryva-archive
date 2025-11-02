# Ryva API

Go backend API server.

## Development

### Prerequisites

- Go 1.22+
- Air (hot reload)
- Supabase database

### Install Air

```bash
go install github.com/cosmtrek/air@latest
```

### Running

```bash
# With hot reload (recommended)
air

# Or from root
pnpm run dev:api

# Without hot reload
go run cmd/server/main.go
```

Air watches `.go` files and automatically rebuilds on changes.

## Project Structure

```
api/
├── cmd/server/       # Application entry
├── internal/
│   ├── config/       # Configuration
│   ├── modules/      # Feature modules (e.g., waitlist)
│   ├── router/       # HTTP routing
│   └── shared/       # Shared utilities
├── db/
│   ├── migrations/   # Database migrations
│   └── queries/      # SQL queries
└── tests/            # Tests (unit/integration/e2e)
```

## Configuration

Air config in `.air.toml`:
- Watches all `.go` files (excludes tests)
- Builds to `tmp/main`
- Auto-restarts on changes

## Testing

```bash
go test ./...              # All tests
go test -cover ./...       # With coverage
go test -v ./...           # Verbose
```

## Building

```bash
go build -o bin/server cmd/server/main.go
# or
make go-build
```

## Database

Using Supabase - set `DATABASE_URL` in `.env`

**Migrations run automatically on API startup.** The API will apply pending migrations before starting the server.

### Creating Migrations

```bash
# From project root
make db-create-migration name=add_users_table

# This creates:
# apps/api/db/migrations/20250102150405_add_users_table.up.sql
# apps/api/db/migrations/20250102150405_add_users_table.down.sql
```

Write your SQL in the `.up.sql` file. The API will apply it automatically on next startup.

## Monitoring

Sentry integration for error tracking. Set `SENTRY_DSN` in `.env`.
See `infra/sentry/sentry.go.example` for setup.
