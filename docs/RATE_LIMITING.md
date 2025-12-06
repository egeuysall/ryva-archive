# Rate Limiting Migration

## Problem

The previous rate limiting implementation used an in-memory rate limiter in the Go application. With 2 backend instances running in production (as configured in `.github/workflows/deploy-backend.yml`), this approach has a critical flaw:

- Each instance maintains its own rate limit state
- With round-robin load balancing, a client can bypass rate limits by hitting different instances
- Example: With a 10 req/min limit, a client could make 10 req/min to instance A + 10 req/min to instance B = **20 req/min total**

## Solution

Rate limiting has been moved to Caddy, which sits in front of all backend instances and can enforce consistent limits across the entire application.

### Changes Made

1. **Removed in-memory rate limiter** from `apps/api/internal/router/router.go`
2. **Added Caddy Dockerfile** at `infra/caddy/Dockerfile` to build Caddy with the rate limiting plugin
3. **Updated Caddyfile** at `infra/caddy/Caddyfile` to configure rate limiting (10 requests per minute per IP)
4. **Updated docker-compose.yml** to build the custom Caddy image instead of using the standard image

### Rate Limiting Configuration

The rate limiting is now configured in `infra/caddy/Caddyfile`:

```caddyfile
rate_limit {
    zone api_zone {
        key {remote_host}    # Rate limit by IP address
        events 10             # 10 requests
        window 1m             # per 1 minute
    }
}
```

This configuration:
- Limits each IP address to 10 requests per minute
- Applies to all routes under `api.ryva.dev`
- Enforced before load balancing to backend instances
- Works consistently regardless of which backend instance handles the request

### Deployment

#### Production Deployment

The custom Caddy image will be built during deployment. The `deploy-backend.yml` workflow will automatically build the Caddy container with the rate limiting plugin.

To deploy manually:

```bash
# SSH into VPS
ssh -p 2222 user@server

# Navigate to project
cd ~/ryva

# Build and deploy
docker compose build caddy
docker compose up -d caddy
docker compose up -d --scale backend=2 backend
```

#### Development

For local development, you can either:

1. **Build the custom Caddy image** (recommended for testing rate limiting):
   ```bash
   docker compose build caddy
   docker compose up -d
   ```

2. **Use the API directly** without Caddy (rate limiting won't work):
   ```bash
   make dev-api
   ```

### Troubleshooting

#### Build Issues in CI/CD

If you encounter TLS certificate issues when building the Caddy image in CI/CD environments (like GitHub Actions), this is often due to network restrictions. The build will work in production environments with proper network access.

Workaround options:
1. Use a pre-built Caddy image with rate limiting plugin from a registry
2. Build the image manually and push to a container registry
3. Use `GOPROXY=direct` or a different proxy

#### Testing Rate Limiting

To test that rate limiting is working:

```bash
# Make multiple rapid requests
for i in {1..15}; do
  curl -s -o /dev/null -w "%{http_code}\n" https://api.ryva.dev/v1/waitlist
  sleep 1
done

# You should see:
# - First 10 requests: 200 or 400 (depending on payload)
# - Requests 11-15: 429 (Too Many Requests)
```

### Alternative: Redis-based Rate Limiting

If you prefer not to use a custom Caddy build, you can implement Redis-based distributed rate limiting:

1. Add Redis to `docker-compose.yml`
2. Install a Go Redis client library
3. Update the rate limiter to use Redis instead of in-memory storage

This approach would work across multiple instances without requiring Caddy customization, but it adds Redis as a dependency.

## Benefits

✅ Consistent rate limiting across all backend instances  
✅ Centralized configuration in Caddyfile  
✅ No application code changes needed for rate limit adjustments  
✅ Better performance (handled at reverse proxy layer)  
✅ Easier to monitor and adjust  

## References

- [Caddy Rate Limiting Plugin](https://github.com/mholt/caddy-ratelimit)
- [Building Custom Caddy](https://caddyserver.com/docs/build)
