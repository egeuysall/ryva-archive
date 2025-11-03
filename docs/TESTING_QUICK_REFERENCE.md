# Testing Quick Reference

Quick reference for common testing commands and patterns.

## Quick Commands

### All Tests

```bash
# Run all tests (frontend + backend)
make test
```

### Frontend Tests

```bash
cd apps/web

# Unit & Integration Tests
pnpm test              # Run once
pnpm test:watch        # Watch mode
pnpm test:ui           # UI mode
pnpm test:coverage     # With coverage

# E2E Tests (Playwright)
pnpm test:e2e          # Run E2E tests
pnpm test:e2e:ui       # Playwright UI mode
pnpm test:e2e:headed   # Run in headed browser
pnpm test:e2e:debug    # Debug mode
```

### Backend Tests

```bash
cd apps/api

make test              # All tests
make test-unit         # Unit tests only
make test-integration  # Integration tests only
make test-e2e          # E2E tests only
make test-coverage     # With coverage report
make test-watch        # Watch mode (requires entr)
```

## Common Patterns

### Frontend Component Test

```typescript
import { render, screen } from '@testing-library/react';
import { describe, it, expect } from 'vitest';
import { userEvent } from '@testing-library/user-event';

describe('Component', () => {
  it('should render correctly', () => {
    render(<Component />);
    expect(screen.getByText('Hello')).toBeInTheDocument();
  });

  it('should handle user interaction', async () => {
    const user = userEvent.setup();
    const handleClick = vi.fn();

    render(<Button onClick={handleClick}>Click</Button>);
    await user.click(screen.getByRole('button'));

    expect(handleClick).toHaveBeenCalledTimes(1);
  });
});
```

### Frontend Async Test

```typescript
import { render, screen, waitFor } from '@testing-library/react';

it('should load data', async () => {
  render(<UserProfile userId="123" />);

  await waitFor(() => {
    expect(screen.getByText('John Doe')).toBeInTheDocument();
  });
});
```

### Backend Unit Test

```go
func TestService_GetUser(t *testing.T) {
    ctx := context.Background()
    mockRepo := new(MockRepository)
    service := NewService(mockRepo)

    expectedUser := &User{ID: "123", Name: "John"}
    mockRepo.On("GetUser", ctx, "123").Return(expectedUser, nil)

    user, err := service.GetUser(ctx, "123")

    assert.NoError(t, err)
    assert.Equal(t, expectedUser, user)
    mockRepo.AssertExpectations(t)
}
```

### Backend HTTP Test

```go
func TestHandler_CreateUser(t *testing.T) {
    handler := NewUserHandler(NewInMemoryStore())

    body, _ := json.Marshal(User{Name: "John"})
    req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(body))
    w := httptest.NewRecorder()

    handler.CreateUser(w, req)

    assert.Equal(t, http.StatusCreated, w.Result().StatusCode)
}
```

### Backend Table-Driven Test

```go
func TestValidate(t *testing.T) {
    tests := []struct {
        name     string
        input    string
        expected bool
    }{
        {"valid input", "test@example.com", true},
        {"empty input", "", false},
        {"invalid format", "notanemail", false},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := Validate(tt.input)
            assert.Equal(t, tt.expected, result)
        })
    }
}
```

## Quick Tips

### Frontend

- Use `screen.getByRole()` over `getByTestId()`
- Use `userEvent` instead of `fireEvent`
- Use `waitFor()` for async operations
- Clean up mocks in `afterEach()`
- Test from user's perspective

### Backend

- Always use `context.Context`
- Use `require` for critical assertions
- Use `assert` for non-critical assertions
- Mock external dependencies
- Test both happy and error paths
- Use table-driven tests for multiple scenarios

## Environment Variables

### Frontend

```bash
PLAYWRIGHT_BASE_URL=http://localhost:3000
CI=true  # Enables CI-specific behavior
```

### Backend

```bash
SKIP_E2E=true          # Skip E2E tests
TEST_DB_URL=...        # Test database URL
TEST_REDIS_URL=...     # Test Redis URL
```

## Coverage Goals

- **Unit Tests**: 80%+ coverage
- **Integration Tests**: Critical paths
- **E2E Tests**: Main user flows

## Debugging

### Frontend

```typescript
// Debug component output
screen.debug();

// Debug specific element
screen.debug(screen.getByRole('button'));

// Log queries
screen.logTestingPlaygroundURL();
```

### Backend

```bash
# Verbose output
go test -v ./...

# Run specific test
go test -v -run TestUserService ./...

# Show coverage
go test -cover ./...
```

## Resources

- [Full Testing Guide](./TESTING.md)
- [Vitest Documentation](https://vitest.dev/)
- [React Testing Library](https://testing-library.com/react)
- [Playwright Documentation](https://playwright.dev/)
- [Go Testing](https://golang.org/pkg/testing/)
- [Testify](https://github.com/stretchr/testify)
