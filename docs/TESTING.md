# Testing Documentation

Quick guide to testing in the Ryva project.

## Overview

We use three types of tests:

- **Unit Tests** - Test individual functions/components
- **Integration Tests** - Test multiple components together
- **E2E Tests** - Test complete user flows

**Frontend:** Vitest, React Testing Library, Playwright
**Backend:** Go testing, testify, httptest

## Running Tests

### Frontend

```bash
cd apps/web

pnpm test              # Run all tests
pnpm test:watch        # Watch mode
pnpm test:coverage     # With coverage
pnpm test:e2e          # E2E tests
```

### Backend

```bash
cd apps/api

make test              # Run all tests
make test-unit         # Unit tests only
make test-integration  # Integration tests only
make test-e2e          # E2E tests only
make test-coverage     # With coverage
```

## Writing Tests

### Frontend Example

```typescript
import { render, screen } from '@testing-library/react';
import { userEvent } from '@testing-library/user-event';

describe('Button', () => {
  it('calls onClick when clicked', async () => {
    const handleClick = vi.fn();
    render(<Button onClick={handleClick}>Click me</Button>);

    await userEvent.click(screen.getByText('Click me'));

    expect(handleClick).toHaveBeenCalled();
  });
});
```

### Backend Example

```go
func TestUserService_GetUser(t *testing.T) {
    ctx := context.Background()
    mockRepo := new(MockRepository)
    service := NewUserService(mockRepo)

    expectedUser := &User{ID: "123", Name: "John"}
    mockRepo.On("GetUser", ctx, "123").Return(expectedUser, nil)

    user, err := service.GetUser(ctx, "123")

    assert.NoError(t, err)
    assert.Equal(t, expectedUser, user)
}
```

## Best Practices

### General

- **Follow AAA Pattern**: Arrange, Act, Assert
- **Keep tests independent** - no shared state
- **Use descriptive names** - describe what's being tested
- **Test edge cases** - empty inputs, errors, boundaries

### Frontend

- Use `screen` queries from React Testing Library
- Prefer `getByRole` over `getByTestId`
- Use `userEvent` instead of `fireEvent`
- Mock external dependencies (APIs, localStorage)

### Backend

- Use table-driven tests for multiple scenarios
- Use `require` for critical assertions that should stop the test
- Always use context in tests
- Mock external services (databases, APIs)
- Test error paths as well as happy paths

### Performance

- Keep unit tests fast (< 100ms)
- Mock slow operations (network, database)
- Aim for 80%+ unit test coverage
- Focus on meaningful tests over 100% coverage

## File Structure

### Frontend

```
apps/web/__tests__/
├── unit/          # Component and function tests
├── integration/   # Multi-component tests
└── e2e/          # Full user flow tests
```

### Backend

```
apps/api/tests/
├── unit/          # Business logic tests
├── integration/   # HTTP handler tests
└── e2e/          # Complete API flow tests
```

## CI/CD

Tests run automatically on push and pull requests via GitHub Actions.

```yaml
# Frontend tests
- run: pnpm test --run
- run: pnpm test:e2e

# Backend tests
- run: make test-all
```

## Troubleshooting

**Frontend:**

- Tests timeout → Increase timeout in `vitest.config.ts`
- Flaky E2E tests → Add explicit waits
- Debug output → Use `screen.debug()`

**Backend:**

- Tests fail on CI → Check timing issues and env vars
- Verbose output → `go test -v ./...`
- Run specific test → `go test -v -run TestName ./...`

## Resources

- [Vitest](https://vitest.dev/)
- [React Testing Library](https://testing-library.com/react)
- [Playwright](https://playwright.dev/)
- [Go Testing](https://golang.org/pkg/testing/)
- [Testify](https://github.com/stretchr/testify)
