# GitHub Workflows - CI/CD Documentation

CI/CD workflows for the Ryva project.

## Workflows

### API CI/CD (`api.yml`)

Runs on changes to `apps/api/**`

- Lint, test (80% coverage), security scans

### Web CI/CD (`web.yml`)

Runs on changes to `apps/web/**`

- Lint, type check, test (80% coverage), E2E tests, security audit

### Other Workflows

- `commit-lint.yml` - Validates conventional commits
- `deploy-backend.yml` - Deploys API to production
- `deploy-frontend.yml` - Deploys web app to Vercel
- `migrations.yml` - Runs database migrations

## Coverage (80% Required)

**API Coverage:**

```bash
cd apps/api
go test -coverprofile=coverage.out -covermode=atomic ./...
go tool cover -func=coverage.out
```

**Web Coverage:**

```bash
cd apps/web
pnpm test:coverage
cat coverage/coverage-summary.json
```

## Common Issues

### Coverage Below 80%

View coverage report:

- API: `go tool cover -html=coverage.out`
- Web: Open `coverage/index.html`

Add tests for business logic or update excludes.

### Tests Failing

Run locally first:

```bash
# API
cd apps/api && make test

# Web
cd apps/web && pnpm test
```

### Lint Errors

```bash
# API
cd apps/api && make lint

# Web
cd apps/web && pnpm lint --fix
```

### Codecov Upload Failed

This is **optional** and won't fail the build. To enable:

1. Get token from [codecov.io](https://codecov.io)
2. Add `CODECOV_TOKEN` secret in GitHub repo settings

## Required Secrets

Add in Settings → Secrets and variables → Actions:

- `VERCEL_TOKEN` - Vercel deployment
- `DATABASE_URL` - Database connection
- `RESEND_API_KEY` - Email service
- `CODECOV_TOKEN` - (optional) Coverage reporting

## Quick Reference

**Skip CI:** Add `[skip ci]` to commit message

**Run locally:**

```bash
# API
cd apps/api && make test && make lint

# Web
cd apps/web && pnpm test && pnpm lint && pnpm type-check
```

**Workflow triggers:** Push/PR to `master`, `develop`, `release/**`, `hotfix/**`

## Best Practices

- Run tests locally before pushing
- Maintain 80% coverage on business logic
- Use conventional commits
- Fix lint/type errors before committing
