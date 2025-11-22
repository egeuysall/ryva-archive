# Testing Documentation

This document provides an overview of the testing strategy and implementation for the Ryva project.

## Overview

The project uses a focused testing approach that prioritizes **business logic** over UI implementation details. This approach:

- Keeps tests maintainable and cost-effective
- Uses mocking to avoid expensive external API calls
- Focuses on critical paths and data transformations
- Achieves high coverage on essential code

## Test Stack

### Backend (Go)

- **Framework**: Go's built-in `testing` package
- **Assertions**: `testify/assert`
- **Mocking**: `testify/mock` (ready for use)
- **Coverage**: `go test` with coverage reports

### Frontend (Next.js)

- **Framework**: Vitest
- **Testing Library**: `@testing-library/react`
- **User Events**: `@testing-library/user-event`
- **Mocking**: Vitest's built-in mocking
- **E2E**: Playwright

## Coverage Targets

- **API**: 80% minimum coverage threshold
- **Web**: 80% minimum coverage threshold
- **Focus**: Business logic, hooks, stores, utilities

## What We Test

### Backend Tests

#### Unit Tests (`apps/api/tests/unit/`)

- Data models and DTOs
- Helper functions (e.g., `StringToPgText`)
- Request/Response structures
- Environment configuration

**Key Files:**

- `waitlist_service_test.go` - DTO and model tests
- `waitlist_repository_test.go` - Helper function tests
- `server_test.go` - Configuration tests

### Frontend Tests

#### Unit Tests (`apps/web/__tests__/unit/`)

- **Stores** (`stores/waitlist.test.ts`)
  - State management
  - Persistence
  - State updates
- **Utilities** (`lib/utils.test.ts`)
  - Class name merging
  - Tailwind utilities

#### Integration Tests (`apps/web/__tests__/integration/`)

- **Hooks** (`waitlist/use-join-waitlist.test.tsx`)
  - API integration with mocked fetch
  - Store updates on success
  - Error handling
  - Network failures

#### E2E Tests (`apps/web/__tests__/e2e/`)

- **Playwright tests** (`waitlist.spec.ts`)
  - Full user flows
  - Browser interactions

## What We DON'T Test

To keep tests maintainable and focused:

- Shadcn UI components (already tested by shadcn)
- Next.js framework internals
- Third-party libraries
- Styling and CSS
- Component rendering details (prefer integration tests)

## Running Tests

### Backend

```bash
cd apps/api

# Run all tests
make test

# Run with coverage
make test-coverage

# Run only unit tests
make test-unit

# Run only integration tests
make test-integration
```

### Frontend

```bash
cd apps/web

# Run all tests
pnpm test

# Run with coverage
pnpm test:coverage

# Run in watch mode
pnpm test:watch

# Run E2E tests
pnpm test:e2e

# Run E2E in UI mode
pnpm test:e2e:ui
```

## CI/CD Integration

Both API and Web workflows automatically:

1. Run tests on every push/PR
2. Generate coverage reports
3. Enforce coverage thresholds (80%)
4. Upload coverage to Codecov (optional)
5. Fail builds if coverage drops below threshold

### Workflow Files

- `.github/workflows/api.yml` - Backend CI/CD
- `.github/workflows/web.yml` - Frontend CI/CD

## Best Practices

### Backend (Go)

1. **Keep tests simple** - Test behavior, not implementation
2. **Use table-driven tests** - For testing multiple scenarios
3. **Mock external dependencies** - Database, email services, etc.
4. **Test error paths** - Ensure proper error handling
5. **Use meaningful test names** - Describe what is being tested

Example:

```go
func TestStringToPgText(t *testing.T) {
    tests := []struct {
        name  string
        input *string
        want  pgtype.Text
    }{
        {
            name:  "nil string returns invalid pgtype.Text",
            input: nil,
            want:  pgtype.Text{Valid: false},
        },
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := waitlist.StringToPgText(tt.input)
            assert.Equal(t, tt.want.Valid, result.Valid)
        })
    }
}
```

### Frontend (TypeScript/React)

1. **Test behavior, not implementation** - Don't test internal state
2. **Use integration tests over unit tests** - Test user flows
3. **Mock external APIs** - Use `vi.fn()` for fetch calls
4. **Clean up after tests** - Reset mocks and stores
5. **Test error states** - Ensure proper error handling

Example:

```typescript
it('should successfully join waitlist', async () => {
  const mockResponse = {
    success: true,
    data: { message: 'Success', position: 42 },
  };

  global.fetch = vi.fn().mockResolvedValueOnce({
    ok: true,
    json: async () => mockResponse,
  });

  const { result } = renderHook(() => useJoinWaitlist(), {
    wrapper: createWrapper(),
  });

  result.current.mutate({ email: 'test@example.com', name: 'Test' });

  await waitFor(() => {
    expect(result.current.isSuccess).toBe(true);
  });
});
```

## Mocking Strategy

### Backend

- Use `testify/mock` for interfaces
- Mock repository and service layers
- Mock email clients to avoid API costs

### Frontend

- Mock `fetch` for API calls
- Mock Next.js router/navigation
- Mock localStorage in setup file
- Use Vitest's built-in mocking

## Coverage Configuration

### Backend (`apps/api`)

Coverage generated with:

```bash
go test -coverprofile=coverage.out -covermode=atomic ./...
```

### Frontend (`apps/web/vitest.config.ts`)

Focused coverage on:

- `src/lib/utils.ts`
- `src/modules/waitlist/hooks/**`
- `src/stores/**`

Excluded from coverage:

- UI components (`src/components/**`)
- Configuration files
- Type definitions
- Sanity CMS
- App directory
- Blog module

## Test File Structure

### Backend

```
apps/api/
├── tests/
│   ├── unit/           # Unit tests
│   ├── integration/    # Integration tests
│   └── e2e/           # End-to-end tests
```

### Frontend

```
apps/web/
├── __tests__/
│   ├── unit/          # Unit tests
│   │   ├── lib/       # Utility tests
│   │   └── stores/    # Store tests
│   ├── integration/   # Integration tests
│   │   └── waitlist/  # Hook tests
│   ├── e2e/           # Playwright tests
│   ├── setup.ts       # Test setup
│   └── utils/         # Test utilities
```

## Continuous Improvement

- Add tests when fixing bugs
- Update tests when refactoring
- Review coverage reports regularly
- Keep mocks up-to-date with APIs
- Run tests before committing

## Troubleshooting

### Coverage below threshold

- Check which files are missing coverage
- Add tests for critical paths
- Consider excluding non-business logic files

### Flaky tests

- Check for race conditions
- Ensure proper cleanup
- Use `waitFor` for async operations
- Reset mocks between tests

### Slow tests

- Use mocks instead of real services
- Parallelize when possible
- Optimize setup/teardown

## Resources

- [Vitest Documentation](https://vitest.dev/)
- [Testing Library](https://testing-library.com/)
- [Playwright](https://playwright.dev/)
- [Go Testing](https://golang.org/pkg/testing/)
- [Testify](https://github.com/stretchr/testify)
