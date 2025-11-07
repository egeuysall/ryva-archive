# Sentry

Error tracking and performance monitoring for Ryva.

## Purpose

Sentry automatically captures and reports:

- Runtime errors and exceptions
- Performance issues and slow requests
- User session replays when errors occur
- Stack traces with context

This helps identify and fix bugs quickly in production.

## Frontend (Next.js)

Configured in:

- `apps/web/sentry.client.config.ts` - Browser errors
- `apps/web/sentry.server.config.ts` - Server errors
- `apps/web/sentry.edge.config.ts` - Edge runtime errors

Features:

- Automatic error tracking
- Session replay (10% of sessions, 100% on errors)
- Performance monitoring
- Privacy: masks all text and media in replays

## Backend (Go API)

Add to `apps/api/.env`:

```env
SENTRY_DSN=https://your-dsn@sentry.io/project-id
SENTRY_ENVIRONMENT=production
```

Leave empty or omit to disable Sentry.

## Viewing Errors

1. Go to https://sentry.io
2. Select your project
3. View Issues, Performance, or Replays tabs

## Best Practices

- Don't log sensitive data (passwords, tokens, PII)
- Use different projects or environments for frontend/backend
- Set up alerts for critical errors
- Review errors regularly
