# Build custom Caddy with rate limiting plugin
# This custom build adds the mholt/caddy-ratelimit plugin to Caddy
# Reference: https://github.com/mholt/caddy-ratelimit
FROM caddy:2.8.4-builder AS builder

# Set GOPROXY to use direct connection or a different proxy to avoid TLS issues
ENV GOPROXY=https://proxy.golang.org,direct
ENV GOSUMDB=sum.golang.org

# Build Caddy with the rate limiting plugin
RUN xcaddy build v2.8.4 \
    --with github.com/mholt/caddy-ratelimit

# Use the official Caddy image as the base for the final image
FROM caddy:2.8.4

# Copy the custom-built Caddy binary from the builder stage
COPY --from=builder /usr/bin/caddy /usr/bin/caddy

# Verify the build includes the rate limiting plugin
RUN caddy list-modules | grep -q rate || (echo "Rate limiting module not found" && exit 1)

# Add health check for Caddy
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD caddy list-modules || exit 1
