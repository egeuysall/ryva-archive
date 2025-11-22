# GitHub Workflows - CI/CD Documentation

This directory contains the CI/CD workflows for the Ryva project.

## Workflows

### 1. API CI/CD (`api.yml`)

Runs on changes to `apps/api/**`

**Jobs:**

- Lint - golangci-lint, go vet, gofmt
- Test - Unit tests with coverage (80% threshold)
- Security - gosec scanner, govulncheck

**Coverage:**

- Target: ≥80%
- File: `apps/api/coverage.out`
- Command: `go test -coverprofile=coverage.out -covermode=atomic ./...`

### 2. Web CI/CD (`web.yml`)

Runs on changes to `apps/web/**`

**Jobs:**

- Lint - ESLint, Prettier
- Type Check - TypeScript compiler
- Test - Unit & integration tests with coverage (80% threshold)
- E2E - Playwright browser tests
- Security - pnpm audit

**Coverage:**

- Target: ≥80%
- File: `apps/web/coverage/coverage-summary.json`
- Command: `pnpm test:coverage`

### 3. Commit Lint (`commit-lint.yml`)

Validates commit messages follow conventional commits

### 4. Deploy Backend (`deploy-backend.yml`)

Deploys API to production

### 5. Deploy Frontend (`deploy-frontend.yml`)

Deploys web app to Vercel

### 6. Migrations (`migrations.yml`)

Runs database migrations

## Coverage Thresholds

Both API and Web enforce **80% minimum coverage** on business logic.

### What's Covered

**API:**

- DTOs and models
- Helper functions
- Service logic (when integration tests added)

**Web:**

- `src/lib/utils.ts`
- `src/stores/**`
- `src/modules/waitlist/hooks/**`

### What's Excluded

**API:**

- `cmd/` - entry points
- `internal/config` - configuration
- Test files

**Web:**

- `src/components/**` - UI components (shadcn)
- `src/app/**` - Next.js app directory
- `src/sanity/**` - CMS configuration
- Config files, type definitions

## Common Issues & Solutions

### Coverage Below Threshold

**Error:**

```
Coverage 45.2% is below threshold 80%
```

**Solution:**

1. Check what's missing: `go tool cover -html=coverage.out` (API) or open `coverage/index.html` (Web)
2. Add tests for critical business logic
3. Update coverage excludes in config if needed

### No Coverage Report Found

**Error (API):**

```
No coverage.out file found, skipping coverage check
```

**Solution:**

- Ensure tests are passing: `go test ./...`
- Check test file names end with `_test.go`
- Verify tests are in `./tests/` or alongside code

**Error (Web):**

```
No coverage report found
```

**Solution:**

- Ensure tests are passing: `pnpm test`
- Check `vitest.config.ts` coverage config
- Verify coverage reporter includes `json-summary`

### ⚠️ Codecov Upload Failed

**Error:**

```
Error: No coverage reports found
Warning: Codecov: Failed to properly upload report
```

**This is OPTIONAL and won't fail the build!**

**Why it happens:**

- No `CODECOV_TOKEN` secret configured
- Invalid token
- Network issues

**Solution (if you want Codecov):**

1. Sign up at [codecov.io](https://codecov.io)
2. Add repository
3. Get upload token
4. Add as `CODECOV_TOKEN` secret in GitHub repo settings

**Solution (if you don't want Codecov):**

- Ignore it - the workflow continues with `fail_ci_if_error: false`
- Or remove the codecov steps from workflows

### Tests Failing

**Check locally first:**

```bash
# API
cd apps/api && make test

# Web
cd apps/web && pnpm test
```

**Common causes:**

- Environment variables missing
- Dependencies not installed
- Flaky tests (use `waitFor` in React tests)
- Mock setup issues

### Lint Errors

**API:**

```bash
cd apps/api && make lint
golangci-lint run --fix  # Auto-fix some issues
```

**Web:**

```bash
cd apps/web && pnpm lint
pnpm lint --fix  # Auto-fix some issues
```

### Type Errors (Web)

```bash
cd apps/web && pnpm type-check
```

Fix TypeScript errors before pushing.

## Running Workflows Locally

### API Tests

```bash
cd apps/api

# Exactly as CI runs it
go test -v -coverprofile=coverage.out -covermode=atomic ./...

# Check coverage
go tool cover -func=coverage.out
```

### Web Tests

```bash
cd apps/web

# Exactly as CI runs it
pnpm install --frozen-lockfile
pnpm test:coverage

# Check coverage
cat coverage/coverage-summary.json
```

## Skipping CI

Add to commit message:

```
[skip ci]
```

Or:

```
[ci skip]
```

## Environment Variables

### Required Secrets

**For Deployments:**

- `VERCEL_TOKEN` - Vercel deployment
- `DATABASE_URL` - Database connection
- `RESEND_API_KEY` - Email service

**Optional:**

- `CODECOV_TOKEN` - Coverage reporting (optional)

### Setting Secrets

1. Go to repository Settings
2. Secrets and variables → Actions
3. New repository secret
4. Add name and value

## Workflow Triggers

### API Workflow Triggers:

- Push to `master`, `develop`, `release/**`, `hotfix/**`
- Pull requests to `master`, `develop`
- Only when `apps/api/**` or workflow file changes

### Web Workflow Triggers:

- Push to `master`, `develop`, `release/**`, `hotfix/**`
- Pull requests to `master`, `develop`
- Only when `apps/web/**`, `package.json`, or workflow file changes

## Performance Tips

### Caching

Both workflows use caching:

- **API:** Go modules cache via `actions/setup-go@v5`
- **Web:** pnpm store cache via `pnpm/action-setup@v4`

### Parallel Jobs

Jobs run in parallel:

- Lint + Test + Security (all parallel)

### Conditional Codecov

Codecov only runs if token exists:

```yaml
if: always() && ${{ secrets.CODECOV_TOKEN != '' }}
```

## Debugging Failed Workflows

1. **Check the logs** - Click on failed job
2. **Look for the error** - Usually near the bottom
3. **Run locally** - Reproduce with same commands
4. **Check recent changes** - What changed since last success?
5. **Re-run jobs** - Sometimes transient failures occur

## Best Practices

**DO:**

- Run tests locally before pushing
- Keep coverage above 80% on business logic
- Write meaningful commit messages
- Fix linter warnings
- Use conventional commits

**DON'T:**

- Skip tests with `[skip ci]` unless necessary
- Commit code that doesn't compile
- Ignore coverage drops
- Push untested code
- Commit secrets or API keys

## Getting Help

1. Check this README
2. Review workflow logs in GitHub Actions tab
3. Run commands locally to reproduce
4. Check `TESTING.md` for test-specific help

## Useful Links

- [GitHub Actions Docs](https://docs.github.com/en/actions)
- [Codecov Docs](https://docs.codecov.com/)
- [Conventional Commits](https://www.conventionalcommits.org/)
