# Tailscale Setup for GitHub Actions

This guide explains how to set up Tailscale for secure deployments from GitHub Actions to your VPS.

## Why Tailscale?

- **Secure**: Encrypted WireGuard VPN, no exposed SSH ports
- **Simple**: No need for custom SSH ports or firewall rules
- **Zero Trust**: VPS only accessible via Tailscale network
- **Reliable**: Works across NAT and firewalls

## Prerequisites

1. Tailscale account (free tier is sufficient)
2. Tailscale installed on your VPS
3. GitHub repository with Actions enabled

## Setup Steps

### 1. Install Tailscale on Your VPS

```bash
# SSH into your VPS
ssh your-vps

# Install Tailscale
curl -fsSL https://tailscale.com/install.sh | sh

# Start Tailscale
sudo tailscale up

# Get your VPS Tailscale IP
tailscale ip -4
# Example output: 100.64.1.2
```

**Save this IP address** - you'll need it for GitHub secrets.

### 2. Create Tailscale OAuth Client

1. Go to [Tailscale Admin Console](https://login.tailscale.com/admin/settings/oauth)
2. Click **Generate OAuth client**
3. Add these scopes:
   - `devices:write` - Allow creating ephemeral devices
4. Add tags: `tag:ci`
5. Click **Generate client**
6. **Save the OAuth Client ID and Secret** - you won't see them again!

### 3. Configure Tailscale ACLs (Access Control Lists)

1. Go to [Tailscale ACL](https://login.tailscale.com/admin/acls)
2. Add the `tag:ci` tag and grant it access to your VPS:

```json
{
  "tagOwners": {
    "tag:ci": ["autogroup:admin"]
  },
  "acls": [
    {
      "action": "accept",
      "src": ["tag:ci"],
      "dst": ["*:*"]
    }
  ]
}
```

3. Click **Save**

### 4. Add GitHub Secrets

Go to your repository: **Settings → Secrets and variables → Actions → New repository secret**

Add these secrets:

| Secret Name          | Value                    | Example                                                       |
| -------------------- | ------------------------ | ------------------------------------------------------------- |
| `TS_OAUTH_CLIENT_ID` | Your OAuth Client ID     | `kABcD1eFgH2iJkL3mNo`                                         |
| `TS_OAUTH_SECRET`    | Your OAuth Client Secret | `tskey-client-kABcD1eFgH2iJkL3mNo-aBcDeFgHiJkLmNoPqRsTuVwXyZ` |
| `VPS_TAILSCALE_IP`   | Your VPS Tailscale IP    | `100.64.1.2`                                                  |
| `VPS_USER`           | Your VPS username        | `root` or `ubuntu`                                            |
| `VPS_SSH_KEY`        | Your SSH private key     | Contents of `~/.ssh/id_ed25519`                               |

### 5. Generate SSH Key (if needed)

If you don't have an SSH key for deployments:

```bash
# On your local machine
ssh-keygen -t ed25519 -C "github-actions" -f ~/.ssh/github_deploy_key

# Copy the public key to your VPS
ssh-copy-id -i ~/.ssh/github_deploy_key.pub user@your-vps-tailscale-ip

# Add the private key to GitHub secrets
cat ~/.ssh/github_deploy_key
# Copy the entire output including -----BEGIN/END----- lines
```

### 6. Test the Connection

Create a test workflow to verify Tailscale connectivity:

```yaml
name: Test Tailscale

on:
  workflow_dispatch:

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
      - name: Setup Tailscale
        uses: tailscale/github-action@v2
        with:
          oauth-client-id: ${{ secrets.TS_OAUTH_CLIENT_ID }}
          oauth-secret: ${{ secrets.TS_OAUTH_SECRET }}
          tags: tag:ci

      - name: Test SSH Connection
        run: |
          mkdir -p ~/.ssh
          echo "${{ secrets.VPS_SSH_KEY }}" > ~/.ssh/deploy_key
          chmod 600 ~/.ssh/deploy_key
          ssh-keyscan -H "${{ secrets.VPS_TAILSCALE_IP }}" >> ~/.ssh/known_hosts

          ssh -i ~/.ssh/deploy_key "${{ secrets.VPS_USER }}@${{ secrets.VPS_TAILSCALE_IP }}" \
            "echo 'Connection successful!' && hostname && uptime"
```

Run this workflow manually from the Actions tab to verify everything works.

## How It Works

1. **GitHub Action starts**: Runner is a fresh Ubuntu VM
2. **Tailscale connects**: Runner joins your Tailscale network as ephemeral device
3. **SSH via Tailscale**: Runner can now SSH to your VPS via Tailscale IP
4. **Deployment runs**: Files sync, containers update, etc.
5. **Action completes**: Ephemeral device automatically removed from network

## Security Benefits

### Before (Custom SSH Port)

- ❌ SSH port exposed to internet
- ❌ Port scanning risks
- ❌ DDoS attack surface
- ❌ Need to manage firewall rules

### After (Tailscale)

- ✅ No exposed ports
- ✅ Encrypted WireGuard VPN
- ✅ Zero trust networking
- ✅ Automatic cleanup of ephemeral devices
- ✅ Built-in ACLs and logging

## Troubleshooting

### "Permission denied (publickey)"

**Fix**: Verify SSH key is correct in GitHub secrets

```bash
# Check authorized_keys on VPS
cat ~/.ssh/authorized_keys

# Ensure public key is present
```

### "Connection refused" or "Host unreachable"

**Fix**: Verify Tailscale is running on VPS

```bash
# On VPS
sudo tailscale status

# Should show "connected"
# If not, restart:
sudo tailscale up
```

### "OAuth authentication failed"

**Fix**: Verify OAuth credentials

- Check `TS_OAUTH_CLIENT_ID` and `TS_OAUTH_SECRET` in GitHub secrets
- Ensure OAuth client has `devices:write` scope
- Verify OAuth client is not revoked in Tailscale admin

### "Device not authorized"

**Fix**: Check Tailscale ACLs

```json
{
  "acls": [
    {
      "action": "accept",
      "src": ["tag:ci"],
      "dst": ["*:*"] // Allow CI to access all devices
    }
  ]
}
```

### GitHub Action fails to connect

**Debug**: Add verbose logging

```yaml
- name: Debug Tailscale
  run: |
    tailscale status
    tailscale ip -4
    ping -c 3 ${{ secrets.VPS_TAILSCALE_IP }}
```

## Monitoring

### Check Tailscale Devices

View all connected devices: https://login.tailscale.com/admin/machines

**Ephemeral devices** (GitHub Actions runners) appear briefly during deployments and auto-remove.

### View Access Logs

Tailscale logs all connections: https://login.tailscale.com/admin/logs

## Migration Checklist

- [x] Install Tailscale on VPS
- [x] Get VPS Tailscale IP
- [x] Create OAuth client
- [x] Configure ACLs with `tag:ci`
- [x] Add GitHub secrets
- [x] Update deploy workflows (remove `-p 2222`)
- [x] Test connection with test workflow
- [x] Run actual deployment
- [ ] Remove old SSH port forwarding (if applicable)
- [ ] Close port 2222 in firewall (optional, for security)

## Cost

**Free tier is sufficient** for CI/CD:

- Up to 100 devices
- Unlimited traffic
- Ephemeral devices don't count toward limit

## Additional Resources

- [Tailscale GitHub Action](https://github.com/tailscale/github-action)
- [Tailscale ACL Documentation](https://tailscale.com/kb/1018/acls)
- [OAuth Clients](https://tailscale.com/kb/1215/oauth-clients)

## Support

If you encounter issues:

1. Check Tailscale status on VPS: `sudo tailscale status`
2. Review GitHub Actions logs
3. Verify all secrets are set correctly
4. Check Tailscale admin console for device status
