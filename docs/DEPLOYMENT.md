# Deployment Guide

## Infrastructure Overview

### Backend Architecture

The Ryva API runs with **3 backend instances** for high availability:

- **Load Balancing**: Caddy reverse proxy with round-robin distribution
- **Health Checks**: Automatic health monitoring every 10 seconds
- **Zero Downtime**: Rolling deployments with seamless updates
- **Failover**: If 1 instance fails, 2 remain (66% capacity)

### Resource Requirements

#### VPS Specifications (Minimum)

- **CPU**: 2-4 cores
- **RAM**: 4-8 GB
- **Storage**: 20 GB SSD
- **Network**: 100 Mbps+

#### Per Backend Instance

- **CPU Limit**: 0.5 cores
- **Memory Limit**: 512 MB
- **Total (3 instances)**: 1.5 CPU cores, 1.5 GB RAM

## Deployment Process

### Automatic Deployment (GitHub Actions)

Deployments trigger automatically on push to `master` branch when changes affect:

- `apps/api/**`
- `docker-compose.yml`
- `infra/caddy/**`
- `.github/workflows/deploy-backend.yml`

**Deployment Steps:**

1. Sync files to VPS via rsync
2. Build new Docker image
3. Tag previous image for rollback
4. Start Caddy reverse proxy
5. Scale backend to 3 instances (rolling update)
6. Wait for all instances to pass health checks
7. Verify scaling and run endpoint tests
8. Clean up old containers

### Manual Deployment

```bash
# SSH into VPS
ssh -p 2222 user@your-vps-host

# Navigate to project
cd ~/ryva

# Pull latest changes
git pull origin master

# Deploy with 3 instances
docker compose up -d --scale backend=3 --build

# Verify deployment
docker compose ps backend

# Check logs
docker compose logs backend --tail=50 -f
```

## Rolling Updates

With 3 instances, you can perform true zero-downtime deployments:

1. **Instance 1**: Stop → Update → Start (2 instances still serving)
2. **Instance 2**: Stop → Update → Start (2 instances still serving)
3. **Instance 3**: Stop → Update → Start (2 instances still serving)

This ensures at least 2 instances are always available (66% capacity minimum).

## Health Checks

### Automatic Health Monitoring

Caddy monitors backend health every 10 seconds:

- **Health URI**: `/health`
- **Expected Status**: 2xx
- **Timeout**: 5 seconds
- **Action**: Remove unhealthy instances from load balancer

### Manual Health Check

```bash
# Via public API
curl https://api.ryva.dev/health

# Via internal Docker network
docker compose exec backend wget -qO- http://localhost:8080/health
```

## Monitoring

### Container Status

```bash
# List all backend instances
docker compose ps backend

# View resource usage
docker stats --no-stream --format "table {{.Name}}\t{{.CPUPerc}}\t{{.MemUsage}}" $(docker compose ps backend -q)

# Count healthy instances
docker compose ps backend | grep -c "healthy"
```

### Logs

```bash
# Follow logs from all instances
docker compose logs backend -f

# Last 100 lines
docker compose logs backend --tail=100

# Specific instance
docker logs ryva-backend-1 -f
```

## Scaling

### Scale Up (Add Instances)

```bash
# Scale to 4 instances
docker compose up -d --scale backend=4 --no-recreate

# Verify
docker compose ps backend
```

### Scale Down (Remove Instances)

```bash
# Scale to 2 instances
docker compose up -d --scale backend=2 --no-recreate

# Verify
docker compose ps backend
```

**Note**: Always maintain at least 2 instances for high availability.

## Rollback

### Quick Rollback to Previous Image

```bash
# SSH into VPS
ssh -p 2222 user@your-vps-host
cd ~/ryva

# Stop current instances
docker compose down backend

# Rollback to previous image
docker tag ryva-backend:previous ryva-backend:latest

# Restart with 3 instances
docker compose up -d --scale backend=3 backend

# Verify
docker compose ps backend
docker compose logs backend --tail=50
```

### Rollback to Specific Git Commit

```bash
# SSH into VPS
cd ~/ryva

# Find the commit to rollback to
git log --oneline -10

# Checkout specific commit
git checkout <commit-hash>

# Rebuild and deploy
docker compose up -d --scale backend=3 --build backend

# Return to master when fixed
git checkout master
```

## Troubleshooting

### Instance Not Starting

```bash
# Check specific instance logs
docker logs ryva-backend-1 --tail=100

# Check health check status
docker inspect ryva-backend-1 | jq '.[0].State.Health'

# Check resource constraints
docker stats ryva-backend-1 --no-stream
```

### All Instances Unhealthy

```bash
# Check if database is accessible
docker compose exec backend wget -qO- http://localhost:8080/health

# Check environment variables
docker compose config | grep -A 20 backend

# Check network connectivity
docker compose exec backend ping -c 3 caddy
```

### High Memory Usage

```bash
# Check memory per instance
docker stats --no-stream

# Increase memory limit in docker-compose.yml
# Edit: memory: 768M (instead of 512M)

# Restart instances
docker compose up -d --force-recreate backend
```

### Caddy Not Routing Traffic

```bash
# Check Caddy status
docker compose ps caddy

# Check Caddy logs
docker compose logs caddy --tail=100

# Verify Caddy can reach backends
docker compose exec caddy wget -qO- http://backend:8080/health

# Reload Caddy config
docker compose exec caddy caddy reload --config /etc/caddy/Caddyfile
```

## Performance Tuning

### Optimize for More Traffic

```yaml
# In docker-compose.yml, increase limits:
deploy:
  replicas: 3
  resources:
    limits:
      cpus: '1.0' # Increase from 0.5
      memory: 1G # Increase from 512M
```

### Add More Instances

For high traffic scenarios, scale to 4-5 instances:

```bash
# Update docker-compose.yml
deploy:
  replicas: 5

# Deploy
docker compose up -d --scale backend=5 backend
```

**VPS Requirements for 5 instances:**

- CPU: 4+ cores
- RAM: 8+ GB

## Best Practices

1. **Always maintain at least 2 instances** for high availability
2. **Use rolling deployments** to avoid downtime
3. **Monitor health checks** after every deployment
4. **Keep previous image tagged** for quick rollback
5. **Test locally** before deploying to production
6. **Review logs** after deployment for errors
7. **Set up alerts** for instance failures (TODO: integrate monitoring)
8. **Backup before major changes** (database migrations)

## Security

### Rate Limiting (via Caddy)

- **Waitlist endpoints**: 5 requests/minute per IP
- **General API**: 100 requests/minute per IP
- **Key**: Client IP address (`{remote_host}`)

### Security Headers

All responses include:

- `X-Content-Type-Options: nosniff`
- `X-Frame-Options: DENY`
- `X-XSS-Protection: 1; mode=block`
- `Strict-Transport-Security: max-age=31536000`
- `Content-Security-Policy: default-src 'self'; ...`

### TLS/SSL

- **Auto HTTPS**: Enabled via Caddy
- **Certificate**: Let's Encrypt (auto-renewed)
- **HSTS**: Enabled with 1-year max-age

## Maintenance

### Update Dependencies

```bash
# Update Go dependencies
cd apps/api
go get -u ./...
go mod tidy

# Rebuild and deploy
cd ~/ryva
docker compose up -d --build backend
```

### Clean Up Disk Space

```bash
# Remove unused images and containers
docker system prune -a -f

# Remove old logs (keep last 30 days)
find /var/log/caddy -name "*.log" -mtime +30 -delete
```

### Database Migrations

```bash
# Run migrations before deploying new version
# See .github/workflows/migrations.yml

# Manual migration
ssh -p 2222 user@your-vps-host
cd ~/ryva
# Run your migration commands here
```

## Monitoring Setup (Future)

**Recommended Tools:**

- Prometheus + Grafana for metrics
- Sentry for error tracking (already configured)
- Uptime monitoring (Betterstack, Pingdom, etc.)
- Log aggregation (Loki, ELK stack)

## Support

For deployment issues:

- Check logs: `docker compose logs backend --tail=100`
- Review this guide: `docs/DEPLOYMENT.md`
- Check GitHub Actions: Failed workflow runs
- Contact: hi@ryva.dev
