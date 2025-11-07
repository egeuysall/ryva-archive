# Sentry Configuration

Sentry is configured for error tracking and performance monitoring across the stack.

## Frontend (Next.js)

Configured in:

- `apps/web/sentry.client.config.ts` - Browser-side errors
- `apps/web/sentry.server.config.ts` - Server-side errors
- `apps/web/sentry.edge.config.ts` - Edge runtime errors

**DSN:** Configured in each file
**Environment:** Automatically set from `NODE_ENV`
**Features:**

- Error tracking
- Performance monitoring (100% sample rate)
- Session replay (10% of sessions, 100% of errors)
- Privacy: masks all text and blocks all media in replays

## Backend (Go API)

**Configuration via Environment Variables:**

Add to `apps/api/.env`:

```env
SENTRY_DSN=https://YOUR_SENTRY_DSN@sentry.io/PROJECT_ID
SENTRY_ENVIRONMENT=production
```

**What gets tracked:**

- Panics and errors
- HTTP request errors (4xx, 5xx)
- Performance traces
- Database query performance (via middleware)

## Environment Setup

### Development

- Environment: `development`
- Debug: Errors logged to console
- Sample rate: 100% (all events tracked)

### Production

- Environment: `production`
- Debug: Disabled
- Sample rate: 100% for errors, 10% for sessions

## Sentry Projects

You should create separate Sentry projects for:

1. **Frontend** - Next.js application
2. **Backend** - Go API

Or use a single project with different environments.

## Viewing Errors

1. Go to https://sentry.io
2. Select your project
3. View Issues, Performance, or Replays tabs

## Best Practices

1. **Don't log sensitive data** - PII, passwords, tokens
2. **Use breadcrumbs** - Add context before errors occur
3. **Set user context** - Identify users for better debugging
4. **Tag releases** - Track which version caused issues
5. **Set up alerts** - Get notified of critical errors

## Disabling Sentry

Remove or leave empty the `SENTRY_DSN` environment variable.
