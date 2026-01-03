#!/bin/bash
# Stripe Integration Test Script
set -e

API_BASE_URL="${API_BASE_URL:-http://localhost:8080}"
JWT_TOKEN="${JWT_TOKEN}"

GREEN='\033[0;32m'
RED='\033[0;31m'
NC='\033[0m'

log_info() { echo -e "${GREEN}✓${NC} $1"; }
log_error() { echo -e "${RED}✗${NC} $1"; }

# Test health
echo "Testing health endpoint..."
curl -sf "$API_BASE_URL/health" | jq '.' && log_info "Health OK"

# Test with auth
if [ -n "$JWT_TOKEN" ]; then
    echo "Testing authenticated endpoints..."
    curl -sf -H "Authorization: Bearer $JWT_TOKEN" "$API_BASE_URL/v1/auth/me" | jq '.' && log_info "Auth OK"
fi

log_info "Basic tests complete"
