#!/bin/bash
# Test webhook endpoint without authentication

set -e

API_URL="${API_URL:-http://localhost:8080}"

echo "=== Webhook-Only Test ==="
echo ""

# Test 1: Health check
echo "1. Testing health endpoint..."
curl -sf "$API_URL/health" > /dev/null && echo "   ✓ Health check passed" || exit 1

# Test 2: Test webhook endpoint (should reject - no signature)
echo "2. Testing webhook endpoint rejects unsigned requests..."
HTTP_CODE=$(curl -s -o /dev/null -w "%{http_code}" -X POST "$API_URL/v1/billing/webhooks/stripe" \
  -H "Content-Type: application/json" \
  -d '{"id": "evt_test"}')

if [ "$HTTP_CODE" = "400" ]; then
  echo "   ✓ Correctly rejected unsigned webhook (400)"
else
  echo "   ✗ Unexpected status code: $HTTP_CODE"
  exit 1
fi

echo ""
echo "=== Webhook Endpoint Tests Passed ==="
echo ""
echo "Now check your Stripe CLI terminal for actual webhook events."
echo "You should see [200] responses for events triggered via 'stripe trigger'."
echo ""
