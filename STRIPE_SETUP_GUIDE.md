# Stripe Setup & Testing Guide

## Step 1: Configure Webhook in Stripe

### Using Stripe Dashboard

1. Go to https://dashboard.stripe.com/test/webhooks
2. Click "Add endpoint"
3. Enter endpoint URL:
   - Development: `https://your-ngrok-url.ngrok.io/v1/billing/webhooks/stripe`
   - Production: `https://api.ryva.dev/v1/billing/webhooks/stripe`

4. Select events to listen to:
   - `checkout.session.completed`
   - `customer.subscription.created`
   - `customer.subscription.updated`
   - `customer.subscription.deleted`
   - `invoice.payment_succeeded`
   - `invoice.payment_failed`

5. Click "Add endpoint"
6. Copy the "Signing secret" (starts with `whsec_`)
7. Add to your `.env`:
   ```env
   STRIPE_WEBHOOK_SECRET=whsec_xxxxxxxxxxxxx
   ```

### Using Stripe CLI (For Local Development)

```bash
# Install Stripe CLI
brew install stripe/stripe-cli/stripe

# Login to Stripe
stripe login

# Forward webhooks to local server
stripe listen --forward-to localhost:8080/v1/billing/webhooks/stripe

# This will output a webhook secret like:
# > Ready! Your webhook signing secret is whsec_xxxxx
# Copy this to your .env file
```

## Step 2: Set Up Environment Variables

Create/update `apps/api/.env`:

```env
# Stripe Configuration
STRIPE_SECRET_KEY=sk_test_51xxxxx
STRIPE_WEBHOOK_SECRET=whsec_xxxxx
STRIPE_PERSONAL_PRICE_ID=price_xxxxx
STRIPE_TEAM_PRICE_ID=price_xxxxx
STRIPE_SUCCESS_URL=http://localhost:3000/billing/success
STRIPE_CANCEL_URL=http://localhost:3000/billing/cancel

# Your existing variables
DATABASE_URL=postgresql://...
JWT_SECRET=your-secret
SUPABASE_URL=https://...
```

Get your Stripe keys from: https://dashboard.stripe.com/test/apikeys

## Step 3: Create Test Products & Prices

### Via Stripe Dashboard

1. Go to https://dashboard.stripe.com/test/products
2. Click "Add product"

**Personal Plan:**

- Name: "Personal Plan"
- Description: "For individuals"
- Pricing: Recurring, Monthly, $10/month
- Copy the price ID (starts with `price_`)
- Add to `.env` as `STRIPE_PERSONAL_PRICE_ID`

**Team Plan:**

- Name: "Team Plan"
- Description: "For teams"
- Pricing: Recurring, Monthly, $20/month
- Copy the price ID
- Add to `.env` as `STRIPE_TEAM_PRICE_ID`

### Via Stripe CLI

```bash
# Create Personal Plan
stripe products create \
  --name="Personal Plan" \
  --description="For individuals"

stripe prices create \
  --product=prod_xxxxx \
  --unit-amount=1000 \
  --currency=usd \
  --recurring[interval]=month

# Create Team Plan
stripe products create \
  --name="Team Plan" \
  --description="For teams"

stripe prices create \
  --product=prod_xxxxx \
  --unit-amount=2000 \
  --currency=usd \
  --recurring[interval]=month
```

## Step 4: Start the Server

```bash
cd apps/api
make build
./bin/server

# You should see:
# Billing module initialized
# Server starting on port :8080
```

## Step 5: Test Checkout Flow

### Get Your JWT Token

```bash
# Login to get a JWT token (use the one you provided)
export JWT_TOKEN="eyJhbGciOiJFUzI1NiIsImtpZCI6Ijc5NmQ3OGVhLWIwMGUtNDI2Zi1iZDM2LWYxNWYyMDZlZjIxMyIsInR5cCI6IkpXVCJ9.eyJpc3MiOiJodHRwczovL3Z3cW1taGFkdGJ0YnBuY3liYXN0LnN1cGFiYXNlLmNvL2F1dGgvdjEiLCJzdWIiOiJkZTFmZDJiMS03OTk0LTQzOTYtODYyOC1lN2NjZDZkNGZjYTYiLCJhdWQiOiJhdXRoZW50aWNhdGVkIiwiZXhwIjoxNzY3MzE4MTQyLCJpYXQiOjE3NjczMTQ1NDIsImVtYWlsIjoiYWhtZXRlZ2V1eXNhbEBnbWFpbC5jb20iLCJwaG9uZSI6IiIsImFwcF9tZXRhZGF0YSI6eyJwcm92aWRlciI6ImVtYWlsIiwicHJvdmlkZXJzIjpbImVtYWlsIl19LCJ1c2VyX21ldGFkYXRhIjp7ImVtYWlsX3ZlcmlmaWVkIjp0cnVlfSwicm9sZSI6ImF1dGhlbnRpY2F0ZWQiLCJhYWwiOiJhYWwxIiwiYW1yIjpbeyJtZXRob2QiOiJwYXNzd29yZCIsInRpbWVzdGFtcCI6MTc2NzMxNDU0Mn1dLCJzZXNzaW9uX2lkIjoiY2FkOGYzMGMtNDQzNC00NGUxLTkyMDctY2VjYTAzZGU3OWVhIiwiaXNfYW5vbnltb3VzIjpmYWxzZX0.RxTK9kMuIAakzJNhNCldc91bZqxAsWol4i2ywmpLgJOclX0HBkaE7v0QtDCPHPcaY25dF4p7I6saVCm5qTUJAA"
```

### Create an Organization First

```bash
curl -X POST http://localhost:8080/v1/organizations \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Test Organization"
  }' | jq '.'

# Save the organization ID from the response
export ORG_ID="<organization-id-from-response>"
```

### Create Checkout Session

```bash
curl -X POST http://localhost:8080/v1/billing/checkout \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d "{
    \"organization_id\": \"$ORG_ID\",
    \"price_id\": \"price_xxxxx\",
    \"success_url\": \"http://localhost:3000/billing/success\",
    \"cancel_url\": \"http://localhost:3000/billing/cancel\"
  }" | jq '.'

# Expected response:
# {
#   "data": {
#     "session_id": "cs_test_xxxxx",
#     "session_url": "https://checkout.stripe.com/c/pay/cs_test_xxxxx"
#   }
# }
```

### Complete the Checkout

1. Copy the `session_url` from the response
2. Open it in your browser
3. Use Stripe test card: `4242 4242 4242 4242`
4. Any future date for expiry (e.g., 12/34)
5. Any 3-digit CVC (e.g., 123)
6. Any ZIP code (e.g., 12345)
7. Complete the payment

## Step 6: Test Webhook Events

### Monitor Webhook Events

In one terminal:

```bash
# Watch server logs
cd apps/api
./bin/server
```

In another terminal (if using Stripe CLI):

```bash
# Watch webhook events
stripe listen --forward-to localhost:8080/v1/billing/webhooks/stripe
```

### Verify checkout.session.completed

After completing checkout in Step 5, you should see in server logs:

```
[INFO] Processing webhook event | event_id=evt_xxxxx event_type=checkout.session.completed
[INFO] Processing checkout session completed | session_id=cs_test_xxxxx
[INFO] Created subscription record | subscription_id=xxxxx
[INFO] Updated organization plan | organization_id=xxxxx plan=team
[INFO] Successfully processed webhook event
```

### Trigger Test Events (Stripe CLI)

```bash
# Test subscription created
stripe trigger customer.subscription.created

# Test subscription updated
stripe trigger customer.subscription.updated

# Test payment succeeded
stripe trigger invoice.payment_succeeded

# Test payment failed
stripe trigger invoice.payment_failed
```

### Check Database

```sql
-- View subscription
SELECT * FROM subscriptions WHERE organization_id = '<your-org-id>';

-- View webhook events
SELECT * FROM stripe_events ORDER BY created_at DESC LIMIT 10;

-- View organization plan
SELECT id, name, plan FROM organizations WHERE id = '<your-org-id>';
```

## Step 7: Verify Subscription Updates

### Get Subscription Status

```bash
curl -X GET "http://localhost:8080/v1/billing/organizations/$ORG_ID/subscription" \
  -H "Authorization: Bearer $JWT_TOKEN" | jq '.'

# Expected response:
# {
#   "data": {
#     "id": "xxxxx",
#     "organization_id": "xxxxx",
#     "plan": "team",
#     "status": "active",
#     "current_period_start": "2024-01-01T00:00:00Z",
#     "current_period_end": "2024-02-01T00:00:00Z",
#     "cancel_at_period_end": false
#   }
# }
```

### Test Subscription Cancellation

```bash
curl -X POST "http://localhost:8080/v1/billing/organizations/$ORG_ID/subscription/cancel" \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{
    "cancel_at_period_end": true
  }' | jq '.'

# Verify cancellation
curl -X GET "http://localhost:8080/v1/billing/organizations/$ORG_ID/subscription" \
  -H "Authorization: Bearer $JWT_TOKEN" | jq '.'

# Should show: "cancel_at_period_end": true
```

### Test Billing Portal

```bash
curl -X POST http://localhost:8080/v1/billing/portal \
  -H "Authorization: Bearer $JWT_TOKEN" \
  -H "Content-Type: application/json" \
  -d "{
    \"organization_id\": \"$ORG_ID\",
    \"return_url\": \"http://localhost:3000/settings\"
  }" | jq '.'

# Response contains portal URL - open in browser to test
```

## Step 8: Test Webhook Signature Verification

### Test Invalid Signature (Should Fail)

```bash
curl -X POST http://localhost:8080/v1/billing/webhooks/stripe \
  -H "Content-Type: application/json" \
  -H "Stripe-Signature: invalid" \
  -d '{
    "id": "evt_test",
    "type": "customer.subscription.created",
    "data": {}
  }'

# Expected: 400 Bad Request - "invalid signature"
```

### Test Missing Signature (Should Fail)

```bash
curl -X POST http://localhost:8080/v1/billing/webhooks/stripe \
  -H "Content-Type: application/json" \
  -d '{
    "id": "evt_test",
    "type": "customer.subscription.created",
    "data": {}
  }'

# Expected: 400 Bad Request - "missing stripe signature"
```

## Step 9: Integration Test Script

```bash
# Run the automated integration test
JWT_TOKEN="$JWT_TOKEN" ./apps/api/scripts/test_stripe_integration.sh
```

## Verification Checklist

- [ ] Webhook endpoint configured in Stripe Dashboard
- [ ] Webhook secret added to .env
- [ ] Server starts successfully with billing module
- [ ] Can create checkout session
- [ ] Can complete checkout with test card
- [ ] checkout.session.completed webhook received
- [ ] Subscription created in database
- [ ] Organization plan updated
- [ ] Can get subscription status
- [ ] Can cancel subscription
- [ ] Can access billing portal
- [ ] Invalid webhook signatures rejected
- [ ] Duplicate webhook events handled
- [ ] All 6 webhook events working

## Troubleshooting

### Webhook Not Receiving Events

1. Check server logs for errors
2. Verify webhook URL is correct
3. Check Stripe Dashboard → Webhooks → Event deliveries
4. Ensure webhook secret matches

### Signature Verification Failing

1. Confirm webhook secret in .env matches Stripe
2. Check server is reading raw request body
3. Verify timestamp isn't too old (5 min limit)

### Subscription Not Created

1. Check server logs for errors
2. Verify organization_id in checkout metadata
3. Check database for subscription record
4. Review Stripe Dashboard for customer/subscription

## Success Criteria

When everything is working, you should see:

1. Checkout session creates successfully
2. Payment completes on Stripe checkout page
3. Webhook events arrive at your endpoint
4. Subscription record created in database
5. Organization plan updated from free to paid
6. Can retrieve subscription via API
7. Can cancel subscription
8. All database transactions complete atomically

## Next Steps

1. Set up webhook monitoring/alerts
2. Add email notifications for payment events
3. Implement subscription plan changes
4. Add usage tracking if needed
5. Configure production webhook endpoint
6. Test with real Stripe account (live mode)

---

Need help? Check logs at:

- Server logs: `./bin/server` output
- Stripe Dashboard: Webhooks → Event deliveries
- Database: Query subscriptions and stripe_events tables
