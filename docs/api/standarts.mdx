# Standards

## Overview

Follow these patterns when building new modules to ensure consistency, maintainability, and proper error handling.

## Architecture Layers

### Handler Layer

Manages HTTP requests and responses. Always extract context first, parse requests, call services, and handle errors.

**Key Points:**

- Use `ctx := r.Context()` first
- Use `appcontext.MustGetUserID(ctx)` for protected routes or `GetUserID(ctx)` for optional auth
- Log with structured fields using `logger.Info/Warn/Error`
- Use `httputil.RespondWithError()` for errors and `httputil.OK()/Created()` for success
- Include `logError` helper function in each handler file

### Service Layer

Contains business logic independent of HTTP concerns.

**Key Points:**

- Always accept `context.Context` as first parameter
- Use shared validators for input validation
- Return `AppError` types
- Keep business logic separate from HTTP and database concerns

### Repository Layer

Handles database operations and returns domain models.

**Key Points:**

- Always accept `context.Context` as first parameter
- Return `AppError` types with `WithInternal()` for error wrapping
- Convert `pgx.ErrNoRows` to `apperrors.NotFound()`
- Use helper functions for type conversions

## Shared Packages

### Error Handling

Common error types:

- `errors.InvalidInput("message")` - 400
- `errors.NotFound("message")` - 404
- `errors.Unauthorized("message")` - 401
- `errors.DatabaseError("message")` - 500

Use `WithInternal(err)` to wrap internal errors.

### HTTP Utilities

- Success: `httputil.OK(w, r, data)`, `httputil.Created(w, r, data)`
- Errors: `httputil.RespondWithError(w, r, err)`

### Logging

Use structured logging with context:

```go
logger.Info(ctx, "message", map[string]interface{}{"key": value})
logger.Error(ctx, "message", err, map[string]interface{}{"key": value})
```

### Context Utilities

- `GetUserID(ctx)` - Returns UUID or error
- `MustGetUserID(ctx)` - Returns UUID or panics (use with auth middleware)
- `GetUserEmail(ctx)`, `MustGetUserEmail(ctx)`

### Validation

```go
normalizedEmail, err := validator.Email(req.Email)
if !validator.IsValidEmail(email) { /* handle */ }
```

## Standard Import Pattern

```go
import (
    appcontext "github.com/egeuysall/ryva/internal/shared/context"
    apperrors "github.com/egeuysall/ryva/internal/shared/errors"
    httputil "github.com/egeuysall/ryva/internal/shared/http"
    "github.com/egeuysall/ryva/internal/shared/logger"
    "github.com/egeuysall/ryva/internal/shared/validator"
)
```

## Creating a New Module

1. **Directory Structure**: Create `handler.go`, `service.go`, `repository.go`, `models.go`, `dto.go` and corresponding test files
2. **Handler**: Implement with service dependency, use `logError` helper, proper HTTP utilities
3. **Service**: Accept context first, use validators, return AppErrors
4. **Repository**: Accept context first, wrap errors with `WithInternal()`, convert database errors
5. **Models**: Add `FromDB()` conversion functions with proper error handling
6. **Tests**: Test all layers independently, use table-driven tests, aim for >80% coverage

## Best Practices

- Always pass `context.Context` as first parameter
- Use shared packages for errors, HTTP, context, and validation
- Use structured logging with `logger` package
- Return `AppError` types from all layers
- Proper error wrapping with `WithInternal()`
- Write comprehensive tests

## Reference Examples

See `internal/modules/auth/` and `internal/modules/waitlist/` for complete reference implementations.
