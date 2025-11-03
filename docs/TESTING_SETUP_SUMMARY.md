# Testing Setup Summary

Overview of the testing infrastructure configured for Ryva.

## What's Configured

### Frontend Testing Stack

#### Vitest (Unit & Integration Tests)

**Location**: `apps/web/vitest.config.ts`

**Features**:
- Fast test runner with HMR support
- React Testing Library integration
- JSDOM environment for browser APIs
- Coverage reporting with v8
- UI mode for interactive testing
- Watch mode for continuous testing

**Test Files**:
- `__tests__/unit/**/*.test.{ts,tsx}` - Component and utility tests
- `__tests__/integration/**/*.test.{ts,tsx}` - Feature integration tests

#### Playwright (E2E Tests)

**Location**: `apps/web/playwright.config.ts`

**Features**:
- Cross-browser testing (Chrome, Firefox, Safari)
- Mobile viewport testing
- Parallel test execution
- Automatic screenshots on failure
- Trace recording for debugging
- Video recording (on failure)

**Test Files**:
- `__tests__/e2e/**/*.spec.ts` - End-to-end test scenarios

#### React Testing Library

**Installed Packages**:
- `@testing-library/react` - Component testing utilities
- `@testing-library/jest-dom` - DOM matchers
- `@testing-library/user-event` - User interaction simulation

**Setup**: `apps/web/__tests__/setup.ts`

### Backend Testing Stack

#### Go Testing

**Location**: `apps/api/Makefile` (test commands)

**Features**:
- Native Go testing library
- Table-driven test support
- Benchmark support
- Coverage reporting

**Test Structure**:
- `tests/unit/` - Isolated function and method tests
- `tests/integration/` - HTTP handler and middleware tests
- `tests/e2e/` - Complete API flow tests

#### Testify

**Features**:
- Assertions (`assert`, `require`)
- Mocking with `mock.Mock`
- Test suites with setup/teardown
- HTTP testing with `httptest`

## Test Commands

### Root Level

```bash
make test              # Run all tests (frontend + backend)
make test-watch        # Run frontend tests in watch mode
```

### Frontend (`apps/web`)

```bash
pnpm test              # Unit + integration tests
pnpm test:watch        # Watch mode
pnpm test:ui           # Interactive UI mode
pnpm test:coverage     # With coverage report
pnpm test:e2e          # E2E tests with Playwright
pnpm test:e2e:ui       # Playwright UI mode
pnpm test:e2e:headed   # Run in visible browser
pnpm test:e2e:debug    # Debug E2E tests
```

### Backend (`apps/api`)

```bash
make test              # All tests
make test-unit         # Unit tests only
make test-integration  # Integration tests only
make test-e2e          # E2E tests only
make test-short        # Skip E2E tests
make test-coverage     # With coverage HTML report
make test-watch        # Continuous testing (requires entr)
make test-verbose      # Detailed output
```

## Directory Structure

```
apps/
├── web/
│   ├── __tests__/
│   │   ├── setup.ts              # Global test setup
│   │   ├── unit/                 # Component & utility tests
│   │   ├── integration/          # Feature integration tests
│   │   └── e2e/                  # End-to-end tests
│   ├── vitest.config.ts          # Vitest configuration
│   └── playwright.config.ts      # Playwright configuration
│
└── api/
    ├── tests/
    │   ├── unit/                 # Unit tests with mocks
    │   ├── integration/          # HTTP handler tests
    │   └── e2e/                  # Complete API flow tests
    └── Makefile                  # Test commands
```

## Key Features

### ✅ Automated Testing

- Pre-commit hooks run tests before commits
- CI/CD integration with GitHub Actions
- Parallel test execution for speed
- Automatic retries for flaky tests

### ✅ Coverage Reporting

- Frontend: v8 coverage with Vitest
- Backend: Go coverage with HTML reports
- Coverage thresholds configured
- CI uploads to codecov (when configured)

### ✅ Developer Experience

- Watch mode for rapid feedback
- UI mode for interactive testing
- Debug mode for troubleshooting
- Fast test execution (unit tests < 100ms)

### ✅ Best Practices

- AAA pattern (Arrange, Act, Assert)
- Independent tests (no shared state)
- Descriptive test names
- Mocked external dependencies
- Both happy path and error cases

## CI/CD Integration

### GitHub Actions

Tests run automatically on:
- Every push
- Every pull request
- Scheduled weekly runs

**Workflow Features**:
- Parallel test execution (frontend + backend)
- Coverage reporting
- Test result artifacts
- Failure notifications

### Pre-commit Hooks

**On Commit**:
- Type checking (TypeScript)
- Linting (ESLint, golangci-lint)
- Formatting (Prettier, gofmt)

**On Push**:
- Go test suite execution

## Configuration Files

### Frontend

| File | Purpose |
|------|---------|
| `vitest.config.ts` | Vitest test runner config |
| `playwright.config.ts` | E2E test configuration |
| `__tests__/setup.ts` | Global test setup & mocks |

### Backend

| File | Purpose |
|------|---------|
| `Makefile` | Test commands and scripts |
| `go.mod` | Dependencies (including testify) |

## Environment Variables

### Frontend Tests

```bash
# Playwright
PLAYWRIGHT_BASE_URL=http://localhost:3000  # E2E test target
CI=true                                    # CI-specific behavior

# Vitest
VITEST_UI_OPEN=false                      # Don't auto-open UI
```

### Backend Tests

```bash
SKIP_E2E=true          # Skip E2E tests
TEST_DB_URL=...        # Test database connection
TEST_REDIS_URL=...     # Test Redis connection
GO_ENV=test            # Test environment
```

## Next Steps

1. **Write Tests**: See [Testing Guide](./TESTING.md) for examples
2. **Run Tests**: Use commands from [Quick Reference](./TESTING_QUICK_REFERENCE.md)
3. **Debug Issues**: Check logs and use debug modes
4. **Monitor Coverage**: Aim for 80%+ on critical code

## Resources

- [Full Testing Documentation](./TESTING.md)
- [Quick Reference Guide](./TESTING_QUICK_REFERENCE.md)
- [Vitest Docs](https://vitest.dev/)
- [Playwright Docs](https://playwright.dev/)
- [React Testing Library](https://testing-library.com/react)
- [Go Testing](https://golang.org/pkg/testing/)
- [Testify](https://github.com/stretchr/testify)
