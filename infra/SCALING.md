# Scaling Reference Guide

Quick reference for scaling Ryva backend instances.

## Current Setup

**Default:** 2 instances (automatic on every deployment)
**Location:** VPS at server.egeuysal.com
**Load Balancer:** Caddy with round-robin

## When to Scale

### Stay at 2 Instances

- CPU usage < 60%
- Response times < 300ms
- Traffic < 200 req/s
- Monthly cost: ~$10-20

### Scale to 3 Instances

Check metrics:

```bash
ssh -p 2222 user@server.egeuysal.com
docker stats --no-stream
```

Scale if you see:

- CPU consistently > 60-70%
- Response times > 300ms
- Memory > 70%
- Traffic > 200 req/s

Resource increase:

- From 1.0 CPU / 1.0 GB RAM
- To 1.5 CPU / 1.5 GB RAM
- Cost increase: +50%

### Scale to 5 Instances

For very high traffic:

- Traffic > 500 req/s
- Peak times (product launches, viral growth)
- 2.5 CPU / 2.5 GB RAM total
- Cost: +150% from baseline

## How to Scale

### View Current Scale

```bash
ssh -p 2222 user@server.egeuysal.com
cd ~/ryva
docker compose ps backend
```

### Scale Up

```bash
# To 3 instances
docker compose up -d --scale backend=3

# To 5 instances
docker compose up -d --scale backend=5

# Verify
docker compose ps backend
```

### Scale Down

```bash
# Back to 2 instances
docker compose up -d --scale backend=2

# To 1 instance (not recommended for production)
docker compose up -d --scale backend=1
```

## Monitoring

### Check Container Health

```bash
docker compose ps backend
docker compose logs backend -f
```

### Check Resource Usage

```bash
# Real-time stats
docker stats

# CPU and Memory per container
docker stats --no-stream --format "table {{.Name}}\t{{.CPUPerc}}\t{{.MemPerc}}"
```

### Check Request Distribution

```bash
# View logs from all backend instances
docker compose logs backend --tail=100

# View specific instance
docker logs ryva-backend-1 -f
```

## Traffic Capacity Guide

| Instances | CPU Total | RAM Total | Req/s Capacity | Monthly Cost |
| --------- | --------- | --------- | -------------- | ------------ |
| 1         | 0.5       | 512 MB    | ~100           | $5-10        |
| 2         | 1.0       | 1.0 GB    | ~200           | $10-20       |
| 3         | 1.5       | 1.5 GB    | ~300           | $15-30       |
| 5         | 2.5       | 2.5 GB    | ~500           | $25-50       |

Note: Actual capacity depends on request complexity, database queries, and external API calls.

## Automatic Deployment

Every push to master automatically deploys with 2 instances:

```bash
git push origin master
# GitHub Actions will:
# 1. Build new image
# 2. Deploy with 2 instances
# 3. Rolling update (zero downtime)
# 4. Health checks
```

Manual scaling must be done via SSH after deployment.

## Troubleshooting

### Instances not starting

```bash
# Check logs
docker compose logs backend

# Check if .env file exists
ls ~/ryva/apps/api/.env

# Rebuild and restart
docker compose build backend
docker compose up -d --scale backend=2
```

### Uneven load distribution

Caddy should distribute evenly. Check health:

```bash
# All instances should show "healthy"
docker compose ps backend

# Check Caddy logs
docker compose logs caddy -f
```

### One instance down

Caddy automatically stops routing to unhealthy instances:

```bash
# Find the problem instance
docker compose ps backend

# Check its logs
docker logs ryva-backend-X

# Restart all instances
docker compose restart backend
```

## Best Practices

1. **Start with 2 instances** - Good balance of HA and cost
2. **Monitor before scaling** - Use actual metrics, not guesses
3. **Scale gradually** - Go from 2 to 3, then 3 to 5
4. **Scale down during low traffic** - Save costs overnight/weekends if appropriate
5. **Test after scaling** - Always check health and performance

## Quick Commands

```bash
# SSH into VPS
ssh -p 2222 user@server.egeuysal.com

# Navigate to project
cd ~/ryva

# Check current scale
docker compose ps backend

# Scale to 3
docker compose up -d --scale backend=3

# Check health
curl -k https://server.egeuysal.com/health

# View stats
docker stats

# View logs
docker compose logs backend -f
```

## Support

If scaling issues persist:

- Check GitHub Actions logs
- Review infra/README.md
- Check Caddy configuration in infra/caddy/Caddyfile
