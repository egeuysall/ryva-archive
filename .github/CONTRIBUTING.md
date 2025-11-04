# Contributing to Ryva

Quick reference for development workflow and setup.

## Setup

### Initial Setup

```bash
# Clone and install
git clone https://github.com/egeuysall/ryva.git
cd ryva
make install

# Set up pre-commit hooks
make pre-commit-install

# Copy environment files
cp .env.example .env
cp apps/web/.env.example apps/web/.env
cp apps/api/.env.example apps/api/.env

# Start development
make dev
```

## Development Workflow

### Common Commands

```bash
make dev          # Start all services
make test         # Run tests
make lint         # Run linters
make format       # Format code
make clean        # Clean up containers and build artifacts
```

### Commit Conventions

Follow [Conventional Commits](https://www.conventionalcommits.org/):

- `feat:` - New feature
- `fix:` - Bug fix
- `docs:` - Documentation changes
- `refactor:` - Code refactoring
- `test:` - Adding or updating tests
- `chore:` - Maintenance tasks

Examples:

```
feat: add user authentication
fix: resolve database connection timeout
docs: update API documentation
```
