# Context Utilities Documentation

## Overview

The `context` package provides type-safe utilities for extracting authenticated user information from request contexts. These utilities work with the auth middleware to provide a clean, consistent API for accessing user data.

## API Reference

### GetUserID

```go
func GetUserID(ctx context.Context) (uuid.UUID, error)
```

Extracts and parses the user ID from context as a UUID. Returns an error if not found or invalid format.

### GetUserEmail

```go
func GetUserEmail(ctx context.Context) (string, error)
```

Extracts the user email from context. Returns an error if not found.

### MustGetUserID

```go
func MustGetUserID(ctx context.Context) uuid.UUID
```

Extracts the user ID from context and panics if not found. Only use in handlers protected by `RequireAuth` middleware.

### MustGetUserEmail

```go
func MustGetUserEmail(ctx context.Context) string
```

Extracts the user email from context and panics if not found. Only use in handlers protected by `RequireAuth` middleware.

## Usage

### Protected Handlers

Use `Must*` variants in routes protected by `RequireAuth` middleware:

```go
func (h *Handler) GetProfile(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()
    userID := appcontext.MustGetUserID(ctx)
    email := appcontext.MustGetUserEmail(ctx)

    profile, err := h.service.GetProfile(ctx, userID)
    // ...
}
```

### Optional Auth Handlers

Use `Get*` variants with error handling for optional authentication:

```go
func (h *Handler) GetResource(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()

    userID, err := appcontext.GetUserID(ctx)
    if err != nil {
        httputil.RespondWithError(w, r, err)
        return
    }

    resource, err := h.service.GetResourceForUser(ctx, userID)
    // ...
}
```

### Conditional Content

```go
func (h *Handler) GetContent(w http.ResponseWriter, r *http.Request) {
    ctx := r.Context()

    userID, err := appcontext.GetUserID(ctx)
    if err != nil {
        return h.getPublicContent(w, r)
    }

    return h.getPersonalizedContent(w, r, userID)
}
```

## Best Practices

- Use `Must*` in protected handlers for cleaner code
- Use `Get*` with error handling for optional auth
- Always pass context from request: `r.Context()`
- Pass parsed UUIDs to services
- Never use `Must*` without `RequireAuth`
- Don't ignore errors from `Get*` functions
- Don't parse user IDs manually
