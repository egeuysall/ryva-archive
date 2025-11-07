# DNS Setup Guide

Configure your DNS to point `api.ryva.dev` to your VPS.

## Quick Setup

Add an **A record** in your DNS provider:

```
Type: A
Name: api
Value: YOUR_VPS_IP_ADDRESS
TTL: 3600 (or Auto)
```

## Step-by-Step Instructions

### 1. Find Your VPS IP Address

```bash
# SSH into your VPS
ssh -p 2222 user@YOUR_VPS_HOST

# Get public IP
curl ifconfig.me
```

### 2. Configure DNS

Go to your DNS provider (where you registered `ryva.dev`):

**Common providers:**

- Cloudflare
- Namecheap
- GoDaddy
- Google Domains
- Route53 (AWS)

**Add A Record:**

| Field | Value                            |
| ----- | -------------------------------- |
| Type  | A                                |
| Name  | api                              |
| Value | YOUR_VPS_IP (e.g., 203.0.113.45) |
| TTL   | 3600                             |
| Proxy | Off (if using Cloudflare)        |

### 3. Verify DNS Propagation

Wait 5-10 minutes, then check:

```bash
# Check DNS resolution
dig api.ryva.dev

# Should show your VPS IP in the ANSWER section
```

Or use online tools:

- https://dnschecker.org
- https://www.whatsmydns.net

### 4. Test Connection

```bash
# Should connect to your VPS
ping api.ryva.dev

# Should show your VPS IP
curl -I http://api.ryva.dev
```

## SSL Certificate

Caddy will automatically provision an SSL certificate from Let's Encrypt once:

1. DNS is pointing to your VPS
2. Ports 80 and 443 are open
3. Domain is accessible from the internet

This usually takes 1-2 minutes after the first deployment.

## Cloudflare Specific

If using Cloudflare:

1. **Set proxy status to "DNS only"** (gray cloud, not orange)
2. **Why:** Caddy needs direct access for SSL certificate provisioning
3. **SSL/TLS mode:** Set to "Full" (not "Flexible")

After SSL is working, you can optionally enable Cloudflare proxy.

## Troubleshooting

### DNS not resolving

```bash
# Clear local DNS cache
# macOS
sudo dscacheutil -flushcache; sudo killall -HUP mDNSResponder

# Linux
sudo systemd-resolve --flush-caches

# Windows
ipconfig /flushdns
```

### SSL certificate fails

Check:

1. DNS points to correct IP: `dig api.ryva.dev`
2. Port 80 is open: `telnet api.ryva.dev 80`
3. Port 443 is open: `telnet api.ryva.dev 443`
4. No firewall blocking: `sudo ufw status` (on VPS)
5. Caddy logs: `docker compose logs caddy`

### Certificate provisioning error

```bash
# Check Caddy logs
docker compose logs caddy -f

# Common issues:
# - DNS not propagated yet (wait 10-30 minutes)
# - Port 80/443 blocked by firewall
# - Another service using port 80/443
# - Rate limit from Let's Encrypt (5 certs per domain per week)
```

## Firewall Configuration

Ensure ports are open on your VPS:

```bash
# Check firewall status
sudo ufw status

# Allow HTTP and HTTPS
sudo ufw allow 80/tcp
sudo ufw allow 443/tcp
sudo ufw allow 443/udp

# Reload firewall
sudo ufw reload
```

## Verification Checklist

After DNS setup and deployment:

- [ ] `dig api.ryva.dev` shows correct IP
- [ ] `ping api.ryva.dev` responds
- [ ] `curl http://api.ryva.dev/health` works
- [ ] `curl https://api.ryva.dev/health` works (may take 1-2 min)
- [ ] Browser shows valid SSL certificate
- [ ] No certificate warnings

## Multiple Environments

For staging:

```
Type: A
Name: api-staging
Value: STAGING_VPS_IP
```

Then update Caddyfile to handle both domains.

## Support

If DNS issues persist:

- Check with your DNS provider support
- Verify domain ownership
- Check for DNSSEC issues
- Wait 24-48 hours for full propagation (rare)
