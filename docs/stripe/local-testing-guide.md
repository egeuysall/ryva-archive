# Stripe Billing - Local Testing Guide

## 🎯 Goal

Verify that the billing integration works end-to-end locally before deploying to production.

---

## ✅ Pre-Flight Checklist

### 1. Servers Running

Check that all required services are running:

```bash
# Check Next.js frontend (should be on port 3000)
lsof -i :3000

# Check Go API backend (should be on port 8080)
lsof -i :8080

# Check PostgreSQL (should be on port 5432)
lsof -i :5432
```

**Expected Status:**

- ✅ Frontend: http://localhost:3000
- ✅ Backend API: http://localhost:8080
- ✅ Database: localhost:5432

### 2. Environment Variables

Verify Stripe configuration is present:

```bash
# Backend - should show 6 STRIPE_ variables
grep "STRIPE_" apps/api/.env | wc -l

# Frontend - should show STRIPE_PUBLISHABLE_KEY and API_URL
grep "NEXT_PUBLIC" apps/web/.env | grep -E "STRIPE|API"
```

**Required Backend Variables:**

- `STRIPE_SECRET_KEY` - Your Stripe secret key (sk*test*...)
- `STRIPE_WEBHOOK_SECRET` - Webhook signing secret (whsec\_...)
- `STRIPE_PERSONAL_PRICE_ID` - Personal plan price ID
- `STRIPE_TEAM_PRICE_ID` - Team plan price ID
- `STRIPE_SUCCESS_URL` - Success redirect (http://localhost:3000/app/billing/success)
- `STRIPE_CANCEL_URL` - Cancel redirect (http://localhost:3000/app/billing/cancel)

**Required Frontend Variables:**

- `NEXT_PUBLIC_API_URL` - API base URL (http://localhost:8080)
- `NEXT_PUBLIC_STRIPE_PUBLISHABLE_KEY` - Publishable key (pk*test*...)

### 3. Stripe CLI Setup

Install and authenticate Stripe CLI:

```bash
# Install (macOS)
brew install stripe/stripe-cli/stripe

# Login to your Stripe account
stripe login

# Verify authentication
stripe config --list
```

---

## 🚀 Testing Procedure

### Step 1: Start Webhook Listener

Open a **new terminal** and start the Stripe CLI webhook listener:

```bash
cd /Users/egeuysal/Developer/ryva

# Forward webhooks to local backend
stripe listen --forward-to http://localhost:8080/v1/billing/webhooks/stripe
```

**Expected Output:**

```
> Ready! You are using Stripe API Version [2024-XX-XX]. Your webhook signing secret is whsec_... (^C to quit)
```

⚠️ **Important**: Keep this terminal open throughout testing. This forwards Stripe events to your local backend.

### Step 2: Access the Application

1. Open browser: http://localhost:3000
2. **Log in** with your test account (or sign up if needed)
3. You should see the dashboard

### Step 3: Create/Select Organization

If you don't have an organization:

1. Look for the organization switcher (top-left or sidebar)
2. Click "Create Organization"
3. Enter a name (e.g., "Test Org")
4. Submit

The new organization will be on the **Free plan** by default.

### Step 4: Navigate to Billing Settings

1. Click **Settings** in the sidebar
2. Click **Billing** in the settings navigation
3. You should see the Billing Management page

**Verify Page Elements:**

- [ ] Current plan badge shows "Free" (gray)
- [ ] No subscription information displayed (free plan)
- [ ] "Upgrade Plan" button is visible
- [ ] No errors in browser console

### Step 5: Test Upgrade Dialog

1. Click the **"Upgrade Plan"** button
2. The upgrade dialog should open

**Verify Dialog Content:**

- [ ] Dialog title: "Upgrade Your Plan"
- [ ] Two plan cards: Personal ($20) and Team ($30)
- [ ] Personal plan shows 100 GB storage, 10 GB bandwidth
- [ ] Team plan shows "Most Popular" badge
- [ ] Team plan shows unlimited members
- [ ] "Select Plan" buttons are enabled
- [ ] Pricing displays correctly

### Step 6: Create Checkout Session

1. Click **"Select Plan"** for Personal plan
2. Loading toast should appear: "Creating checkout session..."

**Check Browser Console:**

```javascript
// Should see API call
POST http://localhost:8080/v1/billing/checkout
```

**Check API Logs (in backend terminal):**

- Should see incoming POST request to `/v1/billing/checkout`
- Should see successful response with session URL

**Expected Behavior:**

- Loading toast appears
- User is redirected to Stripe Checkout page
- URL should be `https://checkout.stripe.com/c/pay/cs_test_...`

### Step 7: Complete Stripe Checkout

On the Stripe Checkout page:

1. **Email**: Enter any test email (e.g., test@example.com)
2. **Card Number**: `4242 4242 4242 4242`
3. **Expiry**: Any future date (e.g., 12/34)
4. **CVC**: Any 3 digits (e.g., 123)
5. **Name**: Any name (e.g., Test User)
6. **Country**: United States (or any)
7. Click **"Pay $20"**

### Step 8: Verify Webhook Events

Switch to the **Stripe CLI terminal** and check for events:

**Expected Events:**

```
[200] POST /v1/billing/webhooks/stripe [evt_xxx] checkout.session.completed
[200] POST /v1/billing/webhooks/stripe [evt_xxx] customer.subscription.created
[200] POST /v1/billing/webhooks/stripe [evt_xxx] invoice.payment_succeeded
```

✅ **All events should return `[200]` status** (successful webhook processing)

⚠️ If you see `[500]` or `[400]`, check backend logs for errors.

### Step 9: Success Page Redirect

After payment:

1. You should be redirected to: `http://localhost:3000/app/billing/success`
2. **Verify Success Page:**
   - [ ] Green checkmark icon displayed
   - [ ] Title: "Subscription Activated!"
   - [ ] Success message displayed
   - [ ] Two buttons: "Go to Dashboard" and "View Billing"

### Step 10: Verify Subscription Update

1. Click **"View Billing"** button
2. You should be back on the Billing Settings page

**Verify Updated Information:**

- [ ] Plan badge now shows "Personal" (blue color)
- [ ] Subscription Status: "Active" (green badge)
- [ ] Next billing date displayed (e.g., "Feb 1, 2025")
- [ ] "Manage Billing" button visible
- [ ] "Upgrade Plan" button removed (already on a paid plan)

### Step 11: Test Billing Portal

1. Click **"Manage Billing"** button
2. Loading toast: "Opening billing portal..."
3. You should be redirected to Stripe Billing Portal

**In the Billing Portal, verify you can:**

- [ ] View subscription details
- [ ] See next invoice date and amount
- [ ] Update payment method
- [ ] View invoice history
- [ ] Cancel subscription (don't cancel yet)

### Step 12: Test Organization Switcher

1. Close the billing portal tab
2. Return to the application
3. Click the **organization switcher** (usually top-left)

**Verify:**

- [ ] Organization name displayed
- [ ] Plan badge shows "Personal" next to the org name
- [ ] Badge color is blue

### Step 13: Test Dashboard Upgrade CTA

1. Navigate to **Dashboard** (home page)
2. If you created a new organization on Free plan earlier, switch to it

**For Free Plan Organizations:**

- [ ] Upgrade CTA card is visible
- [ ] Shows 3 benefits (storage, collaboration, support)
- [ ] "Upgrade Now" button present
- [ ] Can dismiss with X button

**For Paid Organizations:**

- [ ] Upgrade CTA should NOT be visible

### Step 14: Test Subscription Cancellation (Optional)

⚠️ **Warning**: This will cancel the test subscription.

1. Go back to **Settings → Billing**
2. Click **"Manage Billing"**
3. In the Stripe portal, click **"Cancel subscription"**
4. Confirm cancellation with "Cancel at period end"
5. Close portal and return to app

**Verify in Billing Settings:**

- [ ] Status changes to "Canceling" (amber badge)
- [ ] Warning banner appears: "Your subscription will end on..."
- [ ] Expiration date is displayed
- [ ] Can reactivate before period ends

### Step 15: Check Stripe Dashboard

1. Open Stripe Dashboard: https://dashboard.stripe.com/test/dashboard
2. Navigate to **Payments** → View the $20.00 payment
3. Navigate to **Customers** → Find your test customer
4. Navigate to **Subscriptions** → Verify subscription is active
5. Navigate to **Developers → Webhooks** → Check webhook delivery

**Verify:**

- [ ] Payment shows "Succeeded"
- [ ] Customer record exists with correct email
- [ ] Subscription shows "Active" (or "Canceled" if you canceled)
- [ ] All webhook events delivered successfully (3 events with 200 status)

---

## 🐛 Troubleshooting

### Issue: "Upgrade Plan" button doesn't work

**Symptoms**: Click button, nothing happens, or error in console

**Check:**

1. Open browser console (F12)
2. Look for JavaScript errors
3. Check Network tab for API call to `/v1/billing/checkout`

**Possible Causes:**

- API URL not configured: Check `NEXT_PUBLIC_API_URL` in `.env`
- Backend not running: Verify `lsof -i :8080`
- CORS error: Check backend logs for CORS configuration

### Issue: Checkout session creation fails

**Symptoms**: API returns 400 or 500 error

**Check Backend Logs:**

```bash
# Should show error details
tail -f apps/api/logs/api.log
```

**Common Errors:**

- Missing Stripe secret key: Check `STRIPE_SECRET_KEY` in backend `.env`
- Invalid price ID: Verify `STRIPE_PERSONAL_PRICE_ID` matches Stripe Dashboard
- Organization not found: Ensure you're logged in and org exists in database

### Issue: Webhook returns [500] status

**Symptoms**: Stripe CLI shows `[500] POST /v1/billing/webhooks/stripe`

**Check:**

1. Backend logs for detailed error
2. Database connection (webhook tries to update subscription)
3. Webhook signature verification (check `STRIPE_WEBHOOK_SECRET`)

**Debug Command:**

```bash
# Watch backend logs in real-time
cd /Users/egeuysal/Developer/ryva
docker-compose logs -f api
```

### Issue: Subscription doesn't update after checkout

**Symptoms**: Payment succeeds but plan still shows "Free"

**Check:**

1. Stripe CLI webhook terminal - did events arrive?
2. Backend processed webhooks successfully ([200] status)?
3. Database updated: Query `organizations` table for `subscription_plan` column

**Manual Fix:**

```sql
-- Connect to database and check subscription
SELECT id, name, subscription_plan, subscription_status FROM organizations;

-- If not updated, check webhook events
SELECT * FROM webhook_events ORDER BY created_at DESC LIMIT 10;
```

### Issue: Redirect to Stripe fails

**Symptoms**: Checkout session created but no redirect happens

**Check:**

1. Browser console for `window.location` errors
2. Response from `/v1/billing/checkout` contains `session_url`
3. Ad blocker or security extension blocking redirect

**Fix:**

- Disable ad blockers for localhost
- Check browser security settings
- Try different browser

### Issue: Success page shows but plan not updated

**Symptoms**: Redirected to success page immediately but subscription not active

**Possible Cause**: Webhook hasn't processed yet (async)

**Wait and Refresh:**

1. Wait 5-10 seconds
2. Refresh the billing page
3. Check Stripe CLI for delayed webhooks

---

## 📊 Testing Checklist Summary

### Critical Path (Must Work)

- [ ] Billing page loads without errors
- [ ] Current plan displays correctly
- [ ] Upgrade dialog opens and shows plans
- [ ] Checkout session creation succeeds
- [ ] Stripe checkout page loads
- [ ] Payment with test card succeeds
- [ ] Webhook events received and processed ([200] status)
- [ ] Subscription updates in database
- [ ] Success page displays after checkout
- [ ] Billing page shows updated plan and status
- [ ] Organization switcher shows plan badge

### Secondary Features (Should Work)

- [ ] Billing portal session creation succeeds
- [ ] Billing portal opens and displays subscription
- [ ] Can update payment method in portal
- [ ] Can view invoice history
- [ ] Dashboard upgrade CTA displays for free users
- [ ] CTA can be dismissed
- [ ] Subscription cancellation works
- [ ] Status updates to "Canceling" after cancel

### Edge Cases (Nice to Have)

- [ ] Multiple organizations with different plans
- [ ] Switching between orgs shows correct badges
- [ ] Loading states display properly
- [ ] Error handling (try with declined card 4000 0000 0000 0002)
- [ ] Mobile responsive design
- [ ] Dark mode appearance

---

## 🎉 Success Criteria

Your billing integration is **working correctly** if:

✅ All critical path items pass
✅ Webhooks show [200] status in Stripe CLI
✅ Plan updates reflect in UI immediately after checkout
✅ No console errors during the flow
✅ Stripe Dashboard shows the payment and subscription

---

## 📝 Report Template

After testing, use this template to report findings:

````markdown
## Billing Integration Test Report

**Date**: YYYY-MM-DD
**Tester**: Your Name
**Environment**: Local Development

### Test Results

#### Critical Path

- [ ] ✅/❌ Billing page loads
- [ ] ✅/❌ Upgrade dialog works
- [ ] ✅/❌ Checkout session created
- [ ] ✅/❌ Payment succeeded
- [ ] ✅/❌ Webhooks processed (all [200])
- [ ] ✅/❌ Subscription updated
- [ ] ✅/❌ Success page displayed
- [ ] ✅/❌ Plan badge updated

#### Issues Found

1. **Issue**: [Describe issue]
   - **Severity**: Critical/High/Medium/Low
   - **Steps to Reproduce**: [List steps]
   - **Expected**: [What should happen]
   - **Actual**: [What actually happened]
   - **Logs**: [Paste relevant logs]

2. **Issue**: ...

#### Screenshots

[Attach screenshots of key pages]

- Billing settings (before upgrade)
- Upgrade dialog
- Stripe checkout page
- Success page
- Billing settings (after upgrade)
- Stripe CLI webhook log

#### API Responses

**POST /v1/billing/checkout:**

```json
{
  "session_url": "https://checkout.stripe.com/c/pay/cs_test_..."
}
```
````

**GET /v1/billing/organizations/{id}/subscription:**

```json
{
  "plan": "personal",
  "status": "active",
  "current_period_end": "2025-02-01T00:00:00Z"
}
```

#### Recommendations

- [List any improvements or suggestions]

### Overall Status

✅ **PASS** - Ready for production
❌ **FAIL** - Needs fixes before deployment
⚠️ **PARTIAL** - Works but has non-critical issues

```

---

## 🔗 Quick Links

- **Local Frontend**: http://localhost:3000
- **Local Backend API**: http://localhost:8080
- **Stripe Dashboard**: https://dashboard.stripe.com/test
- **Stripe Webhook Events**: https://dashboard.stripe.com/test/webhooks
- **Stripe API Logs**: https://dashboard.stripe.com/test/logs

---

## 📚 Next Steps

After successful local testing:

1. **Document any issues** found and create tasks to fix them
2. **Update Stripe setup docs** with any new findings
3. **Prepare for staging deployment** (swap to live keys)
4. **Create production testing checklist** (similar to this but with real payment)
5. **Set up monitoring** for webhook failures and failed payments

---

**Happy Testing! 🚀**
```
