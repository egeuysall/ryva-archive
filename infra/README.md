# Infrastructure Documentation

This directory contains infrastructure configuration for deploying Ryva.

## Directory Structure

```
infra/
├── caddy/
│   └── Caddyfile      # Reverse proxy and SSL configuration
└── README.md          # This file
```

## Docker Compose Stack

The `docker-compose.yml` in the root directory orchestrates:

- **Backend API** (Go service on port 8080)
- **Caddy** (Reverse proxy with automatic HTTPS)

## Services

### Backend API

- **Containers**: `ryva-backend-1`, `ryva-backend-2`, etc. (when scaled)
- **Port**: 8080 (internal only, not exposed to host)
- **Build**: `apps/api/Dockerfile`
- **Health Check**: `GET /health` every 30s
- **Resources**: 0.5 CPU, 512MB RAM per container
- **Env**: `apps/api/.env`
- **Access**: Only accessible via Caddy reverse proxy

### Caddy

- **Container**: `ryva-caddy`
- **Ports**: 80, 443 (HTTP/HTTPS)
- **Config**: `infra/caddy/Caddyfile`
- **Features**:
  - Automatic HTTPS with Let's Encrypt
  - Health checks to backend
  - Security headers (HSTS, CSP, etc.)
  - Gzip compression
  - JSON access logs
  - 10MB request limit

## Deployment

### Prerequisites

1. VPS with Docker and Docker Compose installed
2. Domain pointing to VPS IP (e.g., `server.egeuysal.com`)
3. Environment variables configured in `apps/api/.env`

### Initial Setup

```bash
# On VPS
cd ~/ryva
make setup-vps  # Creates .env from .env.example
nano ~/ryva/apps/api/.env  # Add your credentials
```

### Deploy

Deployment is automatic via GitHub Actions when pushing to `master`:

```bash
git push origin master
```

The workflow:

1. Syncs files to VPS via rsync
2. Builds Docker images
3. Performs rolling update (zero downtime)
4. Scales to 2 instances by default
5. Runs health checks via Caddy
6. Verifies all instances are healthy

**Manual scaling:** Use workflow_dispatch to deploy with custom scale:

- Go to GitHub Actions → Deploy Backend to VPS → Run workflow
- Choose number of instances (1, 2, 3, or 5)

### Manual Deployment

```bash
# On VPS
cd ~/ryva

# Deploy with default scale (2 instances)
docker compose build backend
docker compose up -d --scale backend=2

# Deploy with custom scale
docker compose up -d --scale backend=3

# Check status
docker compose ps
```

## Configuration

### Caddy Configuration

Edit `infra/caddy/Caddyfile`:

```caddyfile
server.egeuysal.com {
    reverse_proxy backend:8080
    # ... security headers, logging, etc.
}
```

After changes:

```bash
docker compose exec caddy caddy reload --config /etc/caddy/Caddyfile
# Or: make caddy-reload
```

### Environment Variables

Required in `apps/api/.env`:

```env
GO_ENV=production
PORT=8080
SUPABASE_URL=https://xxx.supabase.co
SUPABASE_ANON_KEY=xxx
SUPABASE_SERVICE_ROLE_KEY=xxx
DATABASE_URL=postgresql://xxx
JWT_SECRET=xxx
JWT_EXPIRY=24h
```

## Monitoring

### Container Status

```bash
docker compose ps
docker compose logs -f
docker compose logs backend -f
docker compose logs caddy -f
```

### Health Checks

```bash
# Direct API health check
curl http://localhost:8080/health

# Via Caddy (HTTPS)
curl https://server.egeuysal.com/health
```

### Logs

Caddy logs are stored in the `caddy_logs` volume:

```bash
docker compose exec caddy tail -f /var/log/caddy/api-access.log
```

## Maintenance

### Update Deployment

```bash
cd ~/ryva

# Rolling update (zero downtime)
docker compose build backend
docker compose up -d --scale backend=2 --no-recreate backend

# Or with downtime (simpler)
docker compose down backend
docker compose build backend
docker compose up -d --scale backend=2 backend
```

### Restart Services

```bash
docker compose restart backend
docker compose restart caddy
```

### Stop Everything

```bash
docker compose down
```

### Remove Everything (including volumes)

```bash
docker compose down -v
```

## Troubleshooting

### Backend won't start

```bash
docker compose logs backend
# Check .env file exists and has valid values
# Check PORT is set to 8080
# Check DATABASE_URL is valid
```

### Caddy SSL issues

```bash
docker compose logs caddy
# Ensure domain DNS is pointing to VPS
# Check port 443 is open in firewall
# Verify email in Caddyfile is valid
```

### Health checks failing

```bash
# Check backend is responding
docker compose exec backend wget -qO- http://localhost:8080/health

# Check Caddy can reach backend
docker compose exec caddy wget -qO- http://backend:8080/health
```

### Permission issues

```bash
# The API runs as non-root user 'appuser'
# Ensure mounted volumes have correct permissions
```

## Security

- API runs as non-root user
- Caddy auto-renews SSL certificates
- Security headers enabled (HSTS, CSP, X-Frame-Options)
- Request body limited to 10MB
- Container resource limits enforced
- Secrets via environment variables (never in code)

## Volumes

- `caddy_data`: SSL certificates and Caddy data
- `caddy_config`: Caddy configuration state
- `caddy_logs`: Access logs

Volumes persist across container restarts.

## Network

All services communicate via the `app_net` bridge network:

- Caddy → Backend: `http://backend:8080` (internal DNS resolution to all backend instances)
- External → Caddy: `https://server.egeuysal.com` (HTTPS only)
- Backend is **not** exposed to host ports (only accessible via Caddy)

## CI/CD Workflows

### Backend Deployment

**Trigger**:

- Push to `master` with changes to `apps/api/**`
- Manual workflow_dispatch with scale parameter

**Default scale**: 2 instances

**Steps**:

1. Sync files via rsync
2. Detect current scale
3. Build new Docker image
4. Rolling update (scale up, then remove old)
5. Wait for health checks
6. Verify scaling
7. Health check via Caddy (HTTPS)

**Features**:

- Zero downtime deployment
- Automatic rollback on health check failure
- Configurable scaling (1, 2, 3, or 5 instances)
- Deployment summary with rollback instructions

### Migrations

**Trigger**: Push to `master` with changes to `apps/api/db/migrations/**`

**Steps**:

1. Validate migration files
2. Test on staging (optional)
3. Run migrations on production
4. Verify status

## Performance

### Resource Limits

- Backend: 0.5 CPU, 512MB RAM per container
- Adjust in `docker-compose.yml` based on load

### Horizontal Scaling

The deployment automatically scales to **2 instances by default** for high availability.

**Automatic scaling via GitHub Actions:**

1. Go to Actions → "Deploy Backend to VPS"
2. Click "Run workflow"
3. Select number of instances (1, 2, 3, or 5)
4. Click "Run workflow"

**Manual scaling on VPS:**

```bash
# Scale to 3 instances
docker compose up -d --scale backend=3

# Scale down to 1 instance
docker compose up -d --scale backend=1

# Check current scale
docker compose ps backend
```

**How it works:**

- Docker automatically names containers: `ryva-backend-1`, `ryva-backend-2`, `ryva-backend-3`
- All containers connect to the internal `app_net` network
- Caddy distributes traffic using round-robin load balancing
- Caddy health-checks all instances (stops sending traffic to unhealthy ones)
- Rolling updates ensure zero downtime

**When to scale:**

- **1 instance**: Development, testing, low traffic (<50 req/s)
- **2 instances** (default): Production, high availability, <200 req/s
- **3 instances**: High traffic, 200-500 req/s
- **5 instances**: Very high traffic, >500 req/s

**Resource usage:** Each container uses 0.5 CPU and 512MB RAM

- 2 instances = 1.0 CPU and 1.0GB RAM
- 3 instances = 1.5 CPU and 1.5GB RAM
- 5 instances = 2.5 CPU and 2.5GB RAM

## Backup

### Database

Backup handled by Supabase (managed PostgreSQL).

### Volumes

```bash
# Backup Caddy data (SSL certs)
docker run --rm -v ryva_caddy_data:/data -v $(pwd):/backup alpine tar czf /backup/caddy-backup.tar.gz /data
```

## Support

- GitHub Issues: https://github.com/egeuysall/ryva/issues
- Documentation: https://github.com/egeuysall/ryva
