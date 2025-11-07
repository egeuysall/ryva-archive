# Deployment Checklist

Complete guide to deploy Ryva to production.

## Prerequisites

### 1. VPS Setup

- [ ] VPS running Ubuntu/Debian
- [ ] Docker installed
- [ ] Docker Compose installed
- [ ] SSH access configured (port 2222)
- [ ] User with sudo privileges

### 2. Domain Configuration

- [ ] Domain: `ryva.dev` registered
- [ ] DNS A record: `api.ryva.dev` → VPS IP address
- [ ] DNS propagated (check with `dig api.ryva.dev`)

### 3. GitHub Secrets

Set these in GitHub repository Settings → Secrets:

- [ ] `VPS_SSH_KEY` - SSH private key for VPS access
- [ ] `VPS_HOST` - VPS IP address or hostname
- [ ] `VPS_USER` - SSH username
- [ ] `DATABASE_URL` - PostgreSQL connection string (for migrations)

### 4. Firewall Configuration

On VPS:

```bash
sudo ufw allow 22/tcp    # SSH
sudo ufw allow 2222/tcp  # Custom SSH port
sudo ufw allow 80/tcp    # HTTP
sudo ufw allow 443/tcp   # HTTPS
sudo ufw allow 443/udp   # HTTP/3
sudo ufw enable
```

## Initial Deployment

### Step 1: Setup VPS Directory

```bash
# SSH into VPS
ssh -p 2222 user@YOUR_VPS_IP

# Create project directory
mkdir -p ~/ryva/apps/api

# Clone repository (or wait for GitHub Actions to sync)
cd ~/ryva
```

### Step 2: Configure Environment

```bash
# Create .env file
cd ~/ryva
make setup-vps

# Edit with your credentials
nano ~/ryva/apps/api/.env
```

Required variables:

```env
GO_ENV=production
PORT=8080

SUPABASE_URL=https://xxx.supabase.co
SUPABASE_ANON_KEY=xxx
SUPABASE_SERVICE_ROLE_KEY=xxx
DATABASE_URL=postgresql://xxx

JWT_SECRET=xxx
JWT_EXPIRY=24h

SENTRY_DSN=https://xxx@sentry.io/xxx
SENTRY_ENVIRONMENT=production
```

### Step 3: Deploy

```bash
# Push to master branch
git push origin master

# GitHub Actions will automatically:
# 1. Sync files to VPS
# 2. Build Docker images
# 3. Deploy with 2 backend instances
# 4. Provision SSL certificate
# 5. Run health checks
```

### Step 4: Verify Deployment

```bash
# Check containers are running
ssh -p 2222 user@YOUR_VPS_IP
cd ~/ryva
docker compose ps

# Should see:
# ryva-backend-1  (healthy)
# ryva-backend-2  (healthy)
# ryva-caddy      (running)

# Test health endpoint
curl https://api.ryva.dev/health
```

## Post-Deployment

### Verify SSL Certificate

```bash
# Check certificate
curl -vI https://api.ryva.dev

# Should show:
# - Valid certificate
# - Issued by Let's Encrypt
# - No warnings
```

### Monitor Logs

```bash
# All logs
docker compose logs -f

# Backend only
docker compose logs backend -f

# Caddy only
docker compose logs caddy -f
```

### Check Sentry

1. Go to https://sentry.io
2. Check for any errors
3. Verify events are coming through

## Ongoing Deployments

Every push to master automatically deploys:

```bash
git add .
git commit -m "feat: new feature"
git push origin master

# GitHub Actions handles:
# - Zero-downtime rolling update
# - Health checks
# - Automatic rollback on failure
```

## Scaling

Default: 2 instances

To scale manually:

```bash
ssh -p 2222 user@YOUR_VPS_IP
cd ~/ryva

# Scale to 3 instances
docker compose up -d --scale backend=3

# Scale to 5 instances
docker compose up -d --scale backend=5

# Check current scale
docker compose ps backend
```

## Database Migrations

Migrations run automatically on push to master:

```bash
# Create new migration
make db-create-migration name=add_users_table

# Edit the .up.sql and .down.sql files
# Commit and push

git add apps/api/db/migrations/*
git commit -m "feat: add users table migration"
git push origin master

# GitHub Actions will:
# 1. Validate migration files
# 2. Run migrations on production database
# 3. Verify migration status
```

## Rollback

If deployment fails:

```bash
ssh -p 2222 user@YOUR_VPS_IP
cd ~/ryva

# Stop current containers
docker compose down backend

# View previous images
docker images | grep ryva-backend

# Tag previous image as latest
docker tag ryva-backend:previous ryva-backend:latest

# Restart with previous version
docker compose up -d --scale backend=2 backend
```

## Monitoring

### Resource Usage

```bash
# Real-time stats
docker stats

# CPU and memory per container
docker stats --no-stream
```

### Health Checks

```bash
# External health check
curl https://api.ryva.dev/health

# Internal health check
docker compose exec backend wget -qO- http://localhost:8080/health
```

### Performance

Monitor in Sentry:

- Response times
- Error rates
- Request volume
- Database query performance

## Troubleshooting

### Deployment fails

Check GitHub Actions logs for errors:

- SSH connection issues
- Docker build failures
- Health check failures

### SSL certificate not provisioning

```bash
# Check Caddy logs
docker compose logs caddy

# Common issues:
# - DNS not pointing to VPS
# - Ports 80/443 blocked
# - Another service using port 80/443
# - Let's Encrypt rate limit
```

### Backend not responding

```bash
# Check backend logs
docker compose logs backend

# Common issues:
# - .env file missing or invalid
# - Database connection failed
# - Port 8080 conflict
```

### High CPU/Memory usage

Scale up:

```bash
docker compose up -d --scale backend=3
```

Or increase resource limits in docker-compose.yml

## Maintenance

### Update dependencies

```bash
# Update Docker images
docker compose pull

# Rebuild
docker compose build

# Deploy
docker compose up -d
```

### Backup

Database is managed by Supabase (automatic backups)

Backup Caddy data (SSL certificates):

```bash
docker run --rm -v ryva_caddy_data:/data -v $(pwd):/backup \
  alpine tar czf /backup/caddy-backup.tar.gz /data
```

### Clean up

```bash
# Remove unused images
docker system prune -f

# Remove old containers
docker compose down --remove-orphans
```

## Production URLs

- API: https://api.ryva.dev
- Health: https://api.ryva.dev/health
- Frontend: (Configure in Vercel)

## Support

- GitHub Issues: https://github.com/egeuysall/ryva/issues
- Sentry: https://sentry.io
- Logs: `docker compose logs -f`
