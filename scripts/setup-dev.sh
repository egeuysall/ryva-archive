#!/usr/bin/env bash

################################################################################
# Ryva Development Environment Setup Script
#
# This script performs a comprehensive check and setup of the development
# environment for the Ryva project.
#
# Usage:
#   ./scripts/setup-dev.sh           # Interactive mode
#   ./scripts/setup-dev.sh --auto    # Automatic mode (no prompts)
################################################################################

set -e  # Exit on error

# Parse command line arguments
AUTO_MODE=false
while [[ $# -gt 0 ]]; do
    case $1 in
        --auto|-a)
            AUTO_MODE=true
            shift
            ;;
        --help|-h)
            echo "Usage: ./scripts/setup-dev.sh [OPTIONS]"
            echo ""
            echo "Options:"
            echo "  --auto, -a    Run in automatic mode (no prompts)"
            echo "  --help, -h    Show this help message"
            exit 0
            ;;
        *)
            echo "Unknown option: $1"
            echo "Use --help for usage information"
            exit 1
            ;;
    esac
done

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Counters
WARNINGS=0
ERRORS=0

################################################################################
# Helper Functions
################################################################################

print_header() {
    echo ""
    echo -e "${BLUE}================================${NC}"
    echo -e "${BLUE}$1${NC}"
    echo -e "${BLUE}================================${NC}"
    echo ""
}

print_success() {
    echo -e "${GREEN}✓${NC} $1"
}

print_error() {
    echo -e "${RED}✗${NC} $1"
    ERRORS=$((ERRORS + 1))
}

print_warning() {
    echo -e "${YELLOW}⚠${NC} $1"
    WARNINGS=$((WARNINGS + 1))
}

print_info() {
    echo -e "${BLUE}ℹ${NC} $1"
}

command_exists() {
    command -v "$1" >/dev/null 2>&1
}

version_ge() {
    [ "$(printf '%s\n' "$1" "$2" | sort -V | head -n1)" = "$2" ]
}

################################################################################
# Pre-flight Checks
################################################################################

print_header "Ryva Development Environment Setup"
print_info "Checking development environment..."

################################################################################
# 1. Check Operating System
################################################################################

print_header "1. Operating System Check"

OS="$(uname -s)"
case "$OS" in
    Linux*)
        print_success "Operating System: Linux"
        ;;
    Darwin*)
        print_success "Operating System: macOS"
        ;;
    *)
        print_warning "Operating System: $OS (untested, may have issues)"
        ;;
esac

################################################################################
# 2. Check Required Tools
################################################################################

print_header "2. Required Tools Check"

# Node.js
if command_exists node; then
    NODE_VERSION=$(node --version | sed 's/v//')
    if version_ge "$NODE_VERSION" "20.0.0"; then
        print_success "Node.js $NODE_VERSION (required: >=20.0.0)"
    else
        print_error "Node.js $NODE_VERSION is too old (required: >=20.0.0)"
        print_info "Install from: https://nodejs.org/"
    fi
else
    print_error "Node.js not found (required: >=20.0.0)"
    print_info "Install from: https://nodejs.org/"
fi

# pnpm
if command_exists pnpm; then
    PNPM_VERSION=$(pnpm --version)
    if version_ge "$PNPM_VERSION" "9.0.0"; then
        print_success "pnpm $PNPM_VERSION (required: >=9.0.0)"
    else
        print_error "pnpm $PNPM_VERSION is too old (required: >=9.0.0)"
        print_info "Update with: npm install -g pnpm@latest"
    fi
else
    print_error "pnpm not found (required: >=9.0.0)"
    print_info "Install with: npm install -g pnpm"
fi

# Go
if command_exists go; then
    GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
    if version_ge "$GO_VERSION" "1.21.0"; then
        print_success "Go $GO_VERSION (required: >=1.21.0)"
    else
        print_error "Go $GO_VERSION is too old (required: >=1.21.0)"
        print_info "Install from: https://golang.org/dl/"
    fi
else
    print_error "Go not found (required: >=1.21.0)"
    print_info "Install from: https://golang.org/dl/"
fi

# Air (Go hot reload)
if command_exists air; then
    print_success "Air (Go hot reload) installed"
else
    print_warning "Air not found - required for Go hot reload"
    print_info "Install with: go install github.com/cosmtrek/air@latest"
    print_info "Will attempt to install..."
    if command_exists go; then
        go install github.com/cosmtrek/air@latest && print_success "Air installed successfully" || print_error "Failed to install Air"
    fi
fi

# Docker
if command_exists docker; then
    DOCKER_VERSION=$(docker --version | awk '{print $3}' | sed 's/,//')
    print_success "Docker $DOCKER_VERSION"
else
    print_warning "Docker not found - required for production deployment"
    print_info "Install from: https://docs.docker.com/get-docker/"
fi

# Docker Compose
if command_exists docker-compose || docker compose version >/dev/null 2>&1; then
    print_success "Docker Compose installed"
else
    print_warning "Docker Compose not found - required for production deployment"
    print_info "Install from: https://docs.docker.com/compose/install/"
fi

# pre-commit
if command_exists pre-commit; then
    PRE_COMMIT_VERSION=$(pre-commit --version | awk '{print $2}')
    print_success "pre-commit $PRE_COMMIT_VERSION"
else
    print_error "pre-commit not found - required for git hooks"
    print_info "Install with: pip install pre-commit  OR  brew install pre-commit"
fi

# Git
if command_exists git; then
    GIT_VERSION=$(git --version | awk '{print $3}')
    print_success "Git $GIT_VERSION"
else
    print_error "Git not found"
fi

# golangci-lint
if command_exists golangci-lint; then
    GOLANGCI_VERSION=$(golangci-lint --version | awk '{print $4}' | head -n1)
    print_success "golangci-lint $GOLANGCI_VERSION"
else
    print_warning "golangci-lint not found - required for Go linting"
    print_info "Install from: https://golangci-lint.run/usage/install/"
fi

################################################################################
# 3. Check Project Structure
################################################################################

print_header "3. Project Structure Check"

# Check if we're in the project root
if [ ! -f "Makefile" ] || [ ! -d "apps" ]; then
    print_error "Not in project root directory"
    print_info "Please run this script from the project root: ./scripts/setup-dev.sh"
    exit 1
fi

print_success "Project root directory confirmed"

# Check critical directories
REQUIRED_DIRS=(
    "apps/web"
    "apps/api"
    "apps/web/src"
    "apps/api/cmd"
    "apps/api/internal"
    "apps/api/db/migrations"
    "infra"
    "scripts"
    ".github"
)

for dir in "${REQUIRED_DIRS[@]}"; do
    if [ -d "$dir" ]; then
        print_success "Directory exists: $dir"
    else
        print_error "Missing directory: $dir"
    fi
done

# Check critical files
REQUIRED_FILES=(
    "Makefile"
    ".pre-commit-config.yaml"
    "docker-compose.yml"
    "apps/web/package.json"
    "apps/api/go.mod"
    "apps/api/Makefile"
)

for file in "${REQUIRED_FILES[@]}"; do
    if [ -f "$file" ]; then
        print_success "File exists: $file"
    else
        print_error "Missing file: $file"
    fi
done

################################################################################
# 4. Environment Variables Setup
################################################################################

print_header "4. Environment Variables Setup"

# Root .env
if [ -f ".env" ]; then
    print_success "Root .env file exists"
else
    if [ -f ".env.example" ]; then
        print_warning "Root .env file missing"
        # Debug: Check AUTO_MODE value
        [ -n "${DEBUG}" ] && echo "DEBUG: AUTO_MODE=${AUTO_MODE}"
        if [ "$AUTO_MODE" = "true" ]; then
            [ -n "${DEBUG}" ] && echo "DEBUG: Creating .env file..."
            cp .env.example .env
            print_success "Created .env from .env.example (auto mode)"
            print_warning "⚠ Please edit .env and add your credentials"
        else
            echo -n "Create .env from .env.example? (y/n) "
            read -r REPLY
            if [[ $REPLY =~ ^[Yy]$ ]]; then
                cp .env.example .env
                print_success "Created .env from .env.example"
                print_warning "⚠ Please edit .env and add your credentials"
            fi
        fi
    else
        print_error "Root .env.example not found"
    fi
fi

# Web .env
if [ -f "apps/web/.env" ] || [ -f "apps/web/.env.local" ]; then
    print_success "Web .env file exists"
else
    if [ -f "apps/web/.env.example" ]; then
        print_warning "Web .env file missing"
        if [ "$AUTO_MODE" = "true" ]; then
            cp apps/web/.env.example apps/web/.env
            print_success "Created apps/web/.env from .env.example (auto mode)"
            print_warning "⚠ Please edit apps/web/.env if needed"
        else
            echo -n "Create apps/web/.env from .env.example? (y/n) "
            read -r REPLY
            if [[ $REPLY =~ ^[Yy]$ ]]; then
                cp apps/web/.env.example apps/web/.env
                print_success "Created apps/web/.env from .env.example"
                print_warning "⚠ Please edit apps/web/.env if needed"
            fi
        fi
    else
        print_error "apps/web/.env.example not found"
    fi
fi

# API .env
if [ -f "apps/api/.env" ]; then
    print_success "API .env file exists"
else
    if [ -f "apps/api/.env.example" ]; then
        print_warning "API .env file missing"
        if [ "$AUTO_MODE" = "true" ]; then
            cp apps/api/.env.example apps/api/.env
            print_success "Created apps/api/.env from .env.example (auto mode)"
            print_warning "⚠ Please edit apps/api/.env and add your credentials"
        else
            echo -n "Create apps/api/.env from .env.example? (y/n) "
            read -r REPLY
            if [[ $REPLY =~ ^[Yy]$ ]]; then
                cp apps/api/.env.example apps/api/.env
                print_success "Created apps/api/.env from .env.example"
                print_warning "⚠ Please edit apps/api/.env and add your credentials"
            fi
        fi
    else
        print_error "apps/api/.env.example not found"
    fi
fi

################################################################################
# 5. Dependencies Installation
################################################################################

print_header "5. Dependencies Installation"

# Frontend dependencies
if [ -f "apps/web/package.json" ]; then
    if [ -d "apps/web/node_modules" ]; then
        print_success "Frontend dependencies already installed"
    else
        print_info "Installing frontend dependencies..."
        if command_exists pnpm; then
            cd apps/web && pnpm install && cd ../..
            print_success "Frontend dependencies installed"
        else
            print_error "Cannot install frontend dependencies - pnpm not found"
        fi
    fi
fi

# Backend dependencies
if [ -f "apps/api/go.mod" ]; then
    print_info "Downloading Go dependencies..."
    if command_exists go; then
        cd apps/api && go mod download && cd ../..
        print_success "Go dependencies downloaded"
    else
        print_error "Cannot download Go dependencies - Go not found"
    fi
fi

################################################################################
# 6. Git Hooks Setup
################################################################################

print_header "6. Git Hooks Setup"

if [ -d ".git" ]; then
    print_success "Git repository detected"

    # Check if pre-commit is installed
    if command_exists pre-commit; then
        # Install pre-commit hooks
        print_info "Installing pre-commit hooks..."
        pre-commit install && print_success "pre-commit hook installed" || print_error "Failed to install pre-commit hook"
        pre-commit install --hook-type pre-push && print_success "pre-push hook installed" || print_error "Failed to install pre-push hook"
        pre-commit install --hook-type commit-msg && print_success "commit-msg hook installed" || print_error "Failed to install commit-msg hook"

        # Check if hooks are installed
        if [ -f ".git/hooks/pre-commit" ]; then
            print_success "pre-commit hook verified"
        else
            print_error "pre-commit hook not found after installation"
        fi

        if [ -f ".git/hooks/pre-push" ]; then
            print_success "pre-push hook verified"
        else
            print_error "pre-push hook not found after installation"
        fi

        if [ -f ".git/hooks/commit-msg" ]; then
            print_success "commit-msg hook verified"
        else
            print_error "commit-msg hook not found after installation"
        fi
    else
        print_error "Cannot install git hooks - pre-commit not found"
    fi
else
    print_warning "Not a git repository"
fi

################################################################################
# 7. Build Verification
################################################################################

print_header "7. Build Verification (Optional)"

if [ "$AUTO_MODE" = "true" ]; then
    print_info "Skipping build verification in auto mode"
    RUN_BUILD_VERIFICATION=false
else
    echo -n "Run build verification tests? This may take a few minutes. (y/n) "
    read -r REPLY
    if [[ $REPLY =~ ^[Yy]$ ]]; then
        RUN_BUILD_VERIFICATION=true
    else
        RUN_BUILD_VERIFICATION=false
    fi
fi

if [ "$RUN_BUILD_VERIFICATION" = true ]; then
    # TypeScript type check
    if [ -d "apps/web/node_modules" ] && command_exists pnpm; then
        print_info "Running TypeScript type check..."
        if cd apps/web && pnpm exec tsc --noEmit && cd ../..; then
            print_success "TypeScript type check passed"
        else
            print_error "TypeScript type check failed"
        fi
    fi

    # Go build check
    if [ -f "apps/api/go.mod" ] && command_exists go; then
        print_info "Running Go build check..."
        if cd apps/api && go build -o /tmp/ryva-test ./cmd/server/main.go && cd ../..; then
            print_success "Go build check passed"
            rm -f /tmp/ryva-test
        else
            print_error "Go build check failed"
        fi
    fi

    # Run linters (optional)
    if [ "$AUTO_MODE" = "false" ]; then
        echo -n "Run linters? (y/n) "
        read -r REPLY
        if [[ $REPLY =~ ^[Yy]$ ]]; then
            print_info "Running linters..."
            if command_exists make; then
                make lint || print_warning "Linting found issues"
            fi
        fi
    fi
fi

if [ "$RUN_BUILD_VERIFICATION" = false ]; then
    print_info "Skipping build verification"
fi

################################################################################
# 8. Summary
################################################################################

print_header "Setup Summary"

if [ $ERRORS -eq 0 ] && [ $WARNINGS -eq 0 ]; then
    print_success "✨ Setup completed successfully with no issues!"
    echo ""
    print_info "Next steps:"
    echo "  1. Review and edit .env files with your credentials"
    echo "  2. Run 'make dev' to start development servers"
    echo "  3. Visit http://localhost:3000 for frontend"
    echo "  4. Visit http://localhost:8080 for API"
    echo ""
elif [ $ERRORS -eq 0 ]; then
    print_success "✨ Setup completed with $WARNINGS warning(s)"
    echo ""
    print_info "Please review the warnings above and install any optional tools if needed."
    echo ""
    print_info "Next steps:"
    echo "  1. Review and edit .env files with your credentials"
    echo "  2. Run 'make dev' to start development servers"
    echo ""
else
    print_error "❌ Setup completed with $ERRORS error(s) and $WARNINGS warning(s)"
    echo ""
    print_info "Please fix the errors above before proceeding."
    echo ""
    exit 1
fi

################################################################################
# 9. Quick Reference
################################################################################

print_header "Quick Reference"

echo "Common Commands:"
echo "  make help            - Show all available make commands"
echo "  make dev             - Start both frontend and backend with hot reload"
echo "  make dev-web         - Start only frontend dev server"
echo "  make dev-api         - Start only backend dev server (with Air)"
echo "  make test            - Run all tests"
echo "  make lint            - Lint all code"
echo "  make format          - Format all code"
echo "  make build           - Build all applications"
echo ""
echo "Git Workflow:"
echo "  Commits must follow Conventional Commits format"
echo "  Example: feat(auth): add user login"
echo "  Types: feat, fix, docs, style, refactor, perf, test, build, ci, chore"
echo ""
echo "Documentation:"
echo "  README.md                        - Project overview"
echo "  .github/CONTRIBUTING.md          - Contributing guidelines"
echo "  .github/WORKFLOW.md              - Development workflow"
echo "  docs/TESTING.md                  - Testing guide"
echo ""

print_success "Setup script completed!"
