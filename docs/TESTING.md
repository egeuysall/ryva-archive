# Testing Documentation

This document outlines the testing strategy, setup, and best practices for the Ryva project.

## Table of Contents

- [Overview](#overview)
- [Frontend Testing](#frontend-testing)
  - [Setup](#frontend-setup)
  - [Unit Tests](#frontend-unit-tests)
  - [Integration Tests](#frontend-integration-tests)
  - [E2E Tests](#frontend-e2e-tests)
- [Backend Testing](#backend-testing)
  - [Setup](#backend-setup)
  - [Unit Tests](#backend-unit-tests)
  - [Integration Tests](#backend-integration-tests)
  - [E2E Tests](#backend-e2e-tests)
- [Running Tests](#running-tests)
- [Writing Tests](#writing-tests)
- [Best Practices](#best-practices)
- [CI/CD Integration](#cicd-integration)

## Overview

The project uses a comprehensive testing strategy with three levels of tests:

1. **Unit Tests** - Test individual functions and components in isolation
2. **Integration Tests** - Test interactions between multiple components
3. **E2E Tests** - Test complete user flows and system behavior

### Testing Stack

**Frontend:**
- Vitest - Fast unit testing framework
- React Testing Library - Component testing
- Playwright - E2E browser testing

**Backend:**
- Go testing library - Native Go testing
- testify - Assertions and mocking
- httptest - HTTP handler testing

## Frontend Testing

### Frontend Setup

The frontend testing infrastructure is configured in `apps/web/`:

```
apps/web/
├── vitest.config.ts          # Vitest configuration
├── playwright.config.ts       # Playwright configuration
└── __tests__/
    ├── setup.ts              # Test setup and global mocks
    ├── unit/                 # Unit tests
    ├── integration/          # Integration tests
    └── e2e/                  # E2E tests
```

### Frontend Unit Tests

Unit tests focus on testing individual React components and utility functions in isolation.

**Location:** `apps/web/__tests__/unit/`

**Example:**

```typescript
import { render, screen } from '@testing-library/react';
import { describe, it, expect } from 'vitest';
import { userEvent } from '@testing-library/user-event';
import { Button } from '@/components/Button';

describe('Button', () => {
  it('renders with correct text', () => {
    render(<Button>Click me</Button>);
    expect(screen.getByText('Click me')).toBeInTheDocument();
  });

  it('calls onClick when clicked', async () => {
    const handleClick = vi.fn();
    const user = userEvent.setup();
    
    render(<Button onClick={handleClick}>Click me</Button>);
    await user.click(screen.getByText('Click me'));
    
    expect(handleClick).toHaveBeenCalledTimes(1);
  });
});
```

**Key Features:**
- Test components in isolation
- Mock external dependencies
- Fast execution
- No network calls or database access

### Frontend Integration Tests

Integration tests verify that multiple components work together correctly.

**Location:** `apps/web/__tests__/integration/`

**Example:**

```typescript
import { render, screen, waitFor } from '@testing-library/react';
import { describe, it, expect, vi } from 'vitest';
import { UserProfile } from '@/components/UserProfile';

describe('UserProfile Integration', () => {
  it('fetches and displays user data', async () => {
    global.fetch = vi.fn().mockResolvedValueOnce({
      ok: true,
      json: async () => ({ name: 'John', email: 'john@example.com' }),
    });

    render(<UserProfile userId="123" />);

    await waitFor(() => {
      expect(screen.getByText('John')).toBeInTheDocument();
    });
  });
});
```

**Key Features:**
- Test component interactions
- Mock API calls
- Verify data flow
- Test error handling

### Frontend E2E Tests

E2E tests simulate real user interactions in a browser environment.

**Location:** `apps/web/__tests__/e2e/`

**Example:**

```typescript
import { test, expect } from '@playwright/test';

test('user can login and view dashboard', async ({ page }) => {
  await page.goto('/login');
  
  await page.fill('input[name="email"]', 'user@example.com');
  await page.fill('input[name="password"]', 'password123');
  await page.click('button[type="submit"]');
  
  await expect(page).toHaveURL(/\/dashboard/);
  await expect(page.locator('h1')).toContainText('Dashboard');
});
```

**Key Features:**
- Real browser testing
- Full user flow testing
- Visual regression testing
- Mobile and desktop viewports

## Backend Testing

### Backend Setup

The backend testing infrastructure is configured in `apps/api/`:

```
apps/api/
├── Makefile                  # Test commands
└── tests/
    ├── unit/                 # Unit tests
    ├── integration/          # Integration tests
    └── e2e/                  # E2E tests
```

### Backend Unit Tests

Unit tests focus on testing individual functions and methods with mocked dependencies.

**Location:** `apps/api/tests/unit/`

**Example:**

```go
package unit

import (
    "context"
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/mock"
)

type MockRepository struct {
    mock.Mock
}

func (m *MockRepository) GetUser(ctx context.Context, id string) (*User, error) {
    args := m.Called(ctx, id)
    if args.Get(0) == nil {
        return nil, args.Error(1)
    }
    return args.Get(0).(*User), args.Error(1)
}

func TestUserService_GetUser(t *testing.T) {
    ctx := context.Background()
    mockRepo := new(MockRepository)
    service := NewUserService(mockRepo)

    expectedUser := &User{ID: "123", Name: "John"}
    mockRepo.On("GetUser", ctx, "123").Return(expectedUser, nil)

    user, err := service.GetUser(ctx, "123")

    assert.NoError(t, err)
    assert.Equal(t, expectedUser, user)
    mockRepo.AssertExpectations(t)
}
```

**Key Features:**
- Test business logic in isolation
- Mock all external dependencies
- Fast execution
- Table-driven tests for multiple scenarios

### Backend Integration Tests

Integration tests verify HTTP handlers and middleware with mocked dependencies.

**Location:** `apps/api/tests/integration/`

**Example:**

```go
package integration

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    "github.com/stretchr/testify/assert"
)

func TestUserHandler_CreateUser(t *testing.T) {
    handler := NewUserHandler(NewInMemoryStore())
    
    user := User{Name: "John", Email: "john@example.com"}
    body, _ := json.Marshal(user)
    
    req := httptest.NewRequest(http.MethodPost, "/users", bytes.NewReader(body))
    w := httptest.NewRecorder()
    
    handler.CreateUser(w, req)
    
    res := w.Result()
    defer res.Body.Close()
    
    assert.Equal(t, http.StatusCreated, res.StatusCode)
    
    var created User
    json.NewDecoder(res.Body).Decode(&created)
    assert.NotEmpty(t, created.ID)
    assert.Equal(t, user.Name, created.Name)
}
```

**Key Features:**
- Test HTTP handlers with `httptest`
- Use in-memory stores for isolation
- Test middleware functionality
- Verify request/response handling

### Backend E2E Tests

E2E tests verify complete API flows with a running server.

**Location:** `apps/api/tests/e2e/`

**Example:**

```go
package e2e

import (
    "testing"
    "github.com/stretchr/testify/suite"
)

type E2ETestSuite struct {
    suite.Suite
    server *httptest.Server
    client *http.Client
}

func (suite *E2ETestSuite) SetupSuite() {
    // Initialize test server
    suite.server = httptest.NewServer(setupRouter())
    suite.client = &http.Client{Timeout: 10 * time.Second}
}

func (suite *E2ETestSuite) TestUserCRUDFlow() {
    // Create, Read, Update, Delete flow
}

func TestE2ESuite(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping E2E tests in short mode")
    }
    suite.Run(t, new(E2ETestSuite))
}
```

**Key Features:**
- Test complete workflows
- Use test suites for setup/teardown
- Test concurrent requests
- Verify error handling

## Running Tests

### Frontend Commands

```bash
# Navigate to web directory
cd apps/web

# Run all tests
pnpm test

# Run tests in watch mode
pnpm test:watch

# Run tests with UI
pnpm test:ui

# Run tests with coverage
pnpm test:coverage

# Run E2E tests
pnpm test:e2e

# Run E2E tests with UI
pnpm test:e2e:ui

# Run E2E tests in headed mode
pnpm test:e2e:headed

# Debug E2E tests
pnpm test:e2e:debug
```

### Backend Commands

```bash
# Navigate to API directory
cd apps/api

# Run all tests
make test

# Run unit tests only
make test-unit

# Run integration tests only
make test-integration

# Run E2E tests only
make test-e2e

# Run tests in short mode (skip E2E)
make test-short

# Run tests with coverage
make test-coverage

# Run all tests with detailed output
make test-all

# Run tests in watch mode (requires entr)
make test-watch
```

### Environment Variables

**Backend:**
- `SKIP_E2E=true` - Skip E2E tests
- `TEST_DB_URL` - Database URL for integration tests
- `TEST_REDIS_URL` - Redis URL for integration tests

**Frontend:**
- `PLAYWRIGHT_BASE_URL` - Base URL for E2E tests (default: http://localhost:3000)
- `CI=true` - Enables CI-specific test behavior

## Writing Tests

### Frontend Testing Guidelines

#### Component Tests

```typescript
// Use descriptive test names
describe('LoginForm', () => {
  it('submits form with valid credentials', async () => {
    // Arrange - Set up test data and mocks
    const handleSubmit = vi.fn();
    render(<LoginForm onSubmit={handleSubmit} />);
    
    // Act - Perform user actions
    await userEvent.type(screen.getByLabelText('Email'), 'user@example.com');
    await userEvent.type(screen.getByLabelText('Password'), 'password123');
    await userEvent.click(screen.getByRole('button', { name: 'Login' }));
    
    // Assert - Verify expected behavior
    expect(handleSubmit).toHaveBeenCalledWith({
      email: 'user@example.com',
      password: 'password123',
    });
  });
});
```

#### Async Operations

```typescript
// Use waitFor for async operations
it('displays user data after loading', async () => {
  render(<UserProfile userId="123" />);
  
  await waitFor(() => {
    expect(screen.getByText('John Doe')).toBeInTheDocument();
  });
});
```

#### Mocking

```typescript
// Mock API calls
beforeEach(() => {
  global.fetch = vi.fn();
});

afterEach(() => {
  vi.restoreAllMocks();
});
```

### Backend Testing Guidelines

#### Table-Driven Tests

```go
func TestValidateEmail(t *testing.T) {
    tests := []struct {
        name     string
        email    string
        expected bool
    }{
        {"valid email", "user@example.com", true},
        {"empty email", "", false},
        {"missing @", "userexample.com", false},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            result := validateEmail(tt.email)
            assert.Equal(t, tt.expected, result)
        })
    }
}
```

#### Using Testify

```go
// Use require for critical assertions
user, err := service.GetUser(ctx, "123")
require.NoError(t, err) // Test stops if this fails
assert.Equal(t, "John", user.Name)

// Use assert for non-critical assertions
assert.NotEmpty(t, user.ID)
assert.NotNil(t, user.CreatedAt)
```

#### Context Usage

```go
// Always use context in tests
func TestGetUser(t *testing.T) {
    ctx := context.Background()
    // Or with timeout
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    
    user, err := repo.GetByID(ctx, "123")
    // ...
}
```

## Best Practices

### General Principles

1. **Test Behavior, Not Implementation**
   - Focus on what the code does, not how it does it
   - Avoid testing internal state or private methods

2. **Follow AAA Pattern**
   - Arrange: Set up test data and conditions
   - Act: Execute the code being tested
   - Assert: Verify the expected outcome

3. **Keep Tests Independent**
   - Each test should run in isolation
   - No shared state between tests
   - Use setup/teardown appropriately

4. **Write Clear Test Names**
   - Describe what is being tested
   - Include the expected behavior
   - Use natural language

5. **Test Edge Cases**
   - Empty inputs
   - Null/undefined values
   - Boundary conditions
   - Error scenarios

### Frontend Best Practices

- Use `screen` queries from React Testing Library
- Prefer `getByRole` over `getByTestId`
- Test from the user's perspective
- Mock external dependencies (APIs, localStorage, etc.)
- Use `userEvent` instead of `fireEvent`
- Clean up after tests (mocks, timers, subscriptions)

### Backend Best Practices

- Always return errors, never ignore them
- Use `require` for critical assertions that should stop the test
- Use table-driven tests for multiple scenarios
- Mock external services (databases, APIs, etc.)
- Test error paths as well as happy paths
- Use test helpers to reduce duplication
- Clean up resources (close connections, remove temp files)

### Performance

- Keep unit tests fast (< 100ms each)
- Use parallel test execution when possible
- Mock slow operations (network, database)
- Skip expensive tests in short mode
- Use test fixtures for complex test data

### Coverage Goals

- **Unit Tests**: Aim for 80%+ coverage
- **Integration Tests**: Focus on critical paths
- **E2E Tests**: Cover main user flows

Don't chase 100% coverage - focus on meaningful tests.

## CI/CD Integration

### GitHub Actions Example

```yaml
name: Tests

on: [push, pull_request]

jobs:
  frontend-tests:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: pnpm/action-setup@v2
      - uses: actions/setup-node@v4
        with:
          node-version: '20'
          cache: 'pnpm'
      
      - name: Install dependencies
        run: pnpm install
      
      - name: Run unit tests
        run: pnpm test --run
      
      - name: Run E2E tests
        run: pnpm test:e2e
      
      - name: Upload coverage
        uses: codecov/codecov-action@v3

  backend-tests:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with:
          go-version: '1.25'
      
      - name: Run tests
        run: |
          cd apps/api
          make test-all
      
      - name: Upload coverage
        uses: codecov/codecov-action@v3
```

### Pre-commit Hooks

Add to `.git/hooks/pre-commit`:

```bash
#!/bin/bash

# Run frontend tests
cd apps/web && pnpm test --run --reporter=verbose || exit 1

# Run backend tests
cd ../api && make test-short || exit 1
```

## Troubleshooting

### Common Issues

**Frontend:**

- **Tests timeout**: Increase timeout in `vitest.config.ts`
- **Flaky E2E tests**: Add explicit waits, check for race conditions
- **Mock not working**: Ensure mock is set up before component renders

**Backend:**

- **Tests fail on CI but pass locally**: Check for timing issues, missing env vars
- **Race conditions**: Use proper synchronization, avoid shared state
- **Connection leaks**: Always close connections in teardown

### Debug Tips

**Frontend:**
```typescript
// Debug component output
screen.debug();

// Debug specific element
screen.debug(screen.getByRole('button'));
```

**Backend:**
```go
// Enable verbose output
go test -v ./...

// Run specific test
go test -v -run TestUserService_GetUser ./tests/unit/...
```

## Resources

- [Vitest Documentation](https://vitest.dev/)
- [React Testing Library](https://testing-library.com/react)
- [Playwright Documentation](https://playwright.dev/)
- [Go Testing](https://golang.org/pkg/testing/)
- [Testify](https://github.com/stretchr/testify)
