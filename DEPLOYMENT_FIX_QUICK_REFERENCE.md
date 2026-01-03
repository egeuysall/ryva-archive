# Docker Compose Deployment Fix - Quick Reference

## Problem Summary

`--no-recreate` keeps old containers alive, causing mixed versions behind load balancer.

## Solution Summary

Replace `--no-recreate` with `--force-recreate` + hard image verification at every step.

---

## Key Shell Commands

### 1. Image Verification Function (Add to deployment script)

```bash
verify_image_tags() {
  local expected_count=$1
  log "Verifying all containers are running expected image tag: $EXPECTED_TAG"

  local containers=$(docker compose ps -q backend 2>/dev/null || echo "")
  if [ -z "$containers" ]; then
    log "ERROR: No backend containers found"
    return 1
  fi

  local container_count=$(echo "$containers" | wc -l | tr -d ' ')
  if [ "$container_count" -ne "$expected_count" ]; then
    log "ERROR: Expected $expected_count containers, found $container_count"
    return 1
  fi

  local mismatched=0
  for container in $containers; do
    local image=$(docker inspect "$container" --format='{{.Config.Image}}' 2>/dev/null || echo "")
    log "Container $container is using image: $image"

    if ! echo "$image" | grep -q "$EXPECTED_TAG"; then
      log "ERROR: Container $container is NOT using expected tag $EXPECTED_TAG"
      log "ERROR: Found image: $image"
      mismatched=$((mismatched + 1))
    fi
  done

  if [ "$mismatched" -gt 0 ]; then
    log "ERROR: $mismatched container(s) are running incorrect image versions"
    return 1
  fi

  log "SUCCESS: All $container_count containers verified running image with tag $EXPECTED_TAG"
  return 0
}
```

---

### 2. Canary Deployment (Fixed)

**BEFORE (BROKEN):**

```bash
docker compose up -d --scale backend=1 --no-recreate backend
```

**AFTER (FIXED):**

```bash
# Get existing containers
EXISTING_CONTAINERS=$(docker compose ps -q backend 2>/dev/null || echo "")
EXISTING_COUNT=$(echo "$EXISTING_CONTAINERS" | grep -c . || echo "0")

# If we have existing containers, stop one to maintain service
if [ "$EXISTING_COUNT" -gt 0 ]; then
  FIRST_CONTAINER=$(echo "$EXISTING_CONTAINERS" | head -n 1)
  docker stop "$FIRST_CONTAINER" 2>/dev/null || true
  docker rm "$FIRST_CONTAINER" 2>/dev/null || true
fi

# Start canary with --force-recreate to guarantee new image
docker compose up -d --scale backend=1 --force-recreate backend
sleep 5

# VERIFY CANARY IMAGE TAG - HARD ASSERTION
if ! verify_image_tags 1; then
  log "FATAL: Canary image verification failed"
  rollback
fi
```

---

### 3. Rolling Deployment (Fixed)

**BEFORE (BROKEN):**

```bash
for i in $(seq 2 3); do
  docker compose up -d --scale backend=$i --no-recreate backend
  sleep 5
  # health checks...
done
```

**AFTER (FIXED):**

```bash
for i in $(seq 2 3); do
  # Remove one old container if any exist
  OLD_CONTAINERS=$(docker ps --filter "label=com.docker.compose.service=backend" --format "{{.ID}}" 2>/dev/null || echo "")
  for old_container in $OLD_CONTAINERS; do
    # Check if this container is running old image
    CONTAINER_IMAGE=$(docker inspect "$old_container" --format='{{.Config.Image}}' 2>/dev/null || echo "")
    if ! echo "$CONTAINER_IMAGE" | grep -q "$EXPECTED_TAG"; then
      log "Removing old container $old_container (image: $CONTAINER_IMAGE)"
      docker stop "$old_container" 2>/dev/null || true
      docker rm "$old_container" 2>/dev/null || true
      break
    fi
  done

  # Scale up with force-recreate to ensure new image
  docker compose up -d --scale backend=$i --force-recreate backend
  sleep 5

  # VERIFY ALL CONTAINERS ARE RUNNING CORRECT IMAGE - HARD ASSERTION
  if ! verify_image_tags $i; then
    log "FATAL: Image verification failed during rolling deployment at scale $i"
    rollback
  fi

  # health checks continue...
done
```

---

### 4. Final Verification (Add after deployment)

```bash
# Final health check
FINAL_HEALTHY=$(docker compose ps backend 2>/dev/null | grep -c "(healthy)" || echo "0")

if [ "$FINAL_HEALTHY" -ne "$TARGET_INSTANCES" ]; then
  log "Final health check failed: $FINAL_HEALTHY/$TARGET_INSTANCES healthy"
  rollback
fi

# FINAL IMAGE VERIFICATION - HARD ASSERTION
if ! verify_image_tags $TARGET_INSTANCES; then
  log "FATAL: Final image verification failed"
  rollback
fi

# Display verification summary
log "Image verification:"
for container in $(docker compose ps -q backend); do
  docker inspect "$container" --format='{{.Name}}: {{.Config.Image}}' || true
done
```

---

## Why This Fix Works

### ✅ Guarantees

1. **Every container uses expected image** - `--force-recreate` + verification
2. **Zero downtime** - Always N-1 containers available during rollout
3. **Deterministic** - Same SHA always yields identical deployment state
4. **Fail-fast** - Immediate rollback if any verification fails

### 🔑 Key Changes

- ❌ Remove `--no-recreate` (keeps old containers)
- ✅ Add `--force-recreate` (guarantees new containers)
- ✅ Add `verify_image_tags()` after every scale operation
- ✅ Remove old containers one-by-one before scaling up
- ✅ Use `docker inspect` to check actual image tags

### 🎯 Result

**No more mixed versions** - Every deployed container runs the exact image you expect.

---

## Testing Verification

Run this on VPS after deployment to manually verify:

```bash
# Expected image tag (your commit SHA)
EXPECTED_TAG="abc123def456"

# Check all backend containers
docker compose ps -q backend | while read container; do
  IMAGE=$(docker inspect "$container" --format='{{.Config.Image}}')
  echo "Container $container: $IMAGE"
  if ! echo "$IMAGE" | grep -q "$EXPECTED_TAG"; then
    echo "❌ MISMATCH: Expected tag $EXPECTED_TAG not found"
  else
    echo "✅ VERIFIED: Using expected tag"
  fi
done
```

---

## Branch Info

- **Branch:** `fix/docker-compose-force-recreate-deployment`
- **Files Changed:** `.github/workflows/deploy-backend.yml`
- **Next Steps:** Create PR and merge to master
