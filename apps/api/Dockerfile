# Build stage
FROM golang:1.25-alpine AS builder

# Install git (needed for go modules)
RUN apk add --no-cache git

WORKDIR /app

# Download dependencies separately for caching
COPY go.mod go.sum ./
RUN go mod download && go mod verify

# Copy the rest of the code and build
COPY . .
ARG BUILD_VERSION=1.0.0
ARG TARGETOS
ARG TARGETARCH
RUN go mod tidy && \
  CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
  go build -ldflags="-s -w -X 'main.version=${BUILD_VERSION}' -X 'main.buildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ)'" \
  -o api ./cmd/server/main.go

# Runtime stage
FROM alpine:3.20

# Install minimal packages for health check and security
RUN apk add --no-cache \
    ca-certificates \
    curl \
    && rm -rf /var/cache/apk/*

# Add a non-root user with proper shell
RUN adduser -D -s /bin/sh appuser
USER appuser

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/api .

# Add health check with curl
HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD curl -f -s http://localhost:8080/health || exit 1

# Set proper signal handling
STOPSIGNAL SIGTERM

# Run the binary with proper arguments
CMD ["./api"]
