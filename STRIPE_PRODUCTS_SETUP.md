# 🎉 Stripe Products Setup Complete!

**Date**: January 2, 2026
**Status**: ✅ **READY TO TEST**

---

## ✅ What Was Configured

### Stripe Products Created

#### Personal Plan

- **Product ID**: `prod_TiP8TmPAvwMeKk`
- **Price ID**: `price_1SkyK3FdmNkmoIxq7S2MI1Wc`
- **Amount**: $20.00/month
- **Description**: Perfect for individuals and small projects

#### Team Plan

- **Product ID**: `prod_TiP8bZrXhWa6Ts`
- **Price ID**: `price_1SkyKCFdmNkmoIxq8LZ4TQCt`
- **Amount**: $30.00/month
- **Description**: Best for growing teams and businesses

---

## 🔧 Configuration Updates

### Backend (Go API)

**File**: `apps/api/.env`

```bash
STRIPE_PERSONAL_PRICE_ID=price_1SkyK3FdmNkmoIxq7S2MI1Wc
STRIPE_TEAM_PRICE_ID=price_1SkyKCFdmNkmoIxq8LZ4TQCt
```

✅ Updated and backed up (backup: `apps/api/.env.backup`)

### Frontend (Next.js)

**File**: `apps/web/src/modules/billing/hooks/use-billing-api.ts`

```typescript
const PRICE_IDS = {
  personal: 'price_1SkyK3FdmNkmoIxq7S2MI1Wc', // Personal Plan - $20/month
  team: 'price_1SkyKCFdmNkmoIxq8LZ4TQCt', // Team Plan - $30/month
};
```

✅ Hardcoded price IDs for local testing

---

## 🚀 Next Steps - IMPORTANT!

### 1. Restart Your Backend Server

The backend needs to be restarted to load the new price IDs:

```bash
# Find and kill the current backend process
ps aux | grep "main" | grep -v grep | awk '{print $2}' | xargs kill

# Or if running in a terminal, just Ctrl+C and restart
cd apps/api
go run main.go
```

### 2. Hard Refresh Your Browser

```
Mac: Cmd + Shift + R
Windows/Linux: Ctrl + Shift + R
```

This ensures the new frontend code with updated price IDs is loaded.

### 3. Test the Complete Flow

1. **Navigate to Billing**:
   - Open: http://localhost:3000/app/settings/billing

2. **Start Upgrade Flow**:
   - Click "Upgrade Plan"
   - Select either Personal ($20) or Team ($30)
   - Click "Select Plan"

3. **Expected Result**:
   - ✅ Toast: "Creating checkout session..."
   - ✅ Redirect to Stripe Checkout page
   - ✅ Shows correct plan name and price

4. **Complete Checkout**:
   - Email: test@example.com (or any)
   - Card: 4242 4242 4242 4242
   - Expiry: 12/34 (any future date)
   - CVC: 123 (any 3 digits)
   - Click "Pay $20" or "Pay $30"

5. **Verify Webhooks**:
   - Check your Stripe CLI terminal
   - Should see these events with [200] status:
     ```
     [200] POST .../webhooks/stripe [evt_xxx] checkout.session.completed
     [200] POST .../webhooks/stripe [evt_xxx] customer.subscription.created
     [200] POST .../webhooks/stripe [evt_xxx] invoice.payment_succeeded
     ```

6. **Check Success Page**:
   - Should redirect to: `/app/billing/success`
   - See success message
   - Click "View Billing"

7. **Verify Subscription Updated**:
   - Plan badge shows "Personal" or "Team" (not "Free")
   - Status shows "Active"
   - Next billing date displayed
   - Organization switcher shows plan badge

---

## 🔍 View in Stripe Dashboard

- **Products**: https://dashboard.stripe.com/test/products
- **Prices**: https://dashboard.stripe.com/test/prices
- **Payments**: https://dashboard.stripe.com/test/payments (after checkout)
- **Subscriptions**: https://dashboard.stripe.com/test/subscriptions (after checkout)

---

## 🐛 Troubleshooting

### Issue: Still getting "No such price" error

**Solution**:

1. Restart backend server (it's still using old config)
2. Check backend logs show new price IDs

### Issue: Frontend shows old price IDs

**Solution**:

1. Hard refresh browser (Cmd+Shift+R)
2. Check Network tab - request should have new price ID

### Issue: Backend not loading new config

**Check**:

```bash
# Verify .env file was updated
cat apps/api/.env | grep STRIPE_.*PRICE_ID

# Should show:
# STRIPE_PERSONAL_PRICE_ID=price_1SkyK3FdmNkmoIxq7S2MI1Wc
# STRIPE_TEAM_PRICE_ID=price_1SkyKCFdmNkmoIxq8LZ4TQCt
```

### Issue: Webhook events not arriving

**Solution**:

1. Ensure Stripe CLI is still running
2. Check the webhook listener terminal
3. Restart if needed:
   ```bash
   stripe listen --forward-to http://localhost:8080/v1/billing/webhooks/stripe
   ```

---

## 📊 Test Card Reference

### Successful Payment

```
Card:   4242 4242 4242 4242
Expiry: 12/34 (any future date)
CVC:    123 (any 3 digits)
ZIP:    12345 (any)
```

### Declined Payment (for testing)

```
Card: 4000 0000 0000 0002
```

### 3D Secure Required (for testing)

```
Card: 4000 0025 0000 3155
```

---

## 📝 What Changed

### Issue #1 - API Contract Mismatch

- ✅ **Fixed**: Frontend now uses snake_case field names
- Files: `apps/web/src/lib/api/types/billing.ts`, `use-billing-api.ts`

### Issue #2 - Missing Stripe Products

- ✅ **Fixed**: Created Personal and Team products in Stripe
- Commands: `stripe products create`, `stripe prices create`

### Issue #3 - Backend Configuration

- ✅ **Fixed**: Updated `apps/api/.env` with actual Stripe price IDs

### Issue #4 - Frontend Price IDs

- ✅ **Fixed**: Hardcoded actual price IDs in frontend hook

---

## 🎯 Success Criteria

Your billing integration is working if:

1. ✅ Billing page loads without errors
2. ✅ Upgrade dialog shows correct prices ($20, $30)
3. ✅ Clicking "Select Plan" creates checkout session
4. ✅ Redirects to Stripe Checkout
5. ✅ Checkout shows correct product and price
6. ✅ Payment succeeds with test card
7. ✅ Webhooks show [200] status
8. ✅ Redirects to success page
9. ✅ Plan updates in billing settings
10. ✅ Badge shows in org switcher

---

## 🚨 IMPORTANT: Restart Backend!

**Don't forget to restart your backend server!** The new price IDs won't be loaded until you do.

```bash
# Stop the current backend (Ctrl+C in its terminal)
# Then restart:
cd apps/api
go run main.go
```

---

## 📚 Related Documentation

- Setup Guide: `docs/stripe/setup.md`
- Testing Guide: `docs/stripe/local-testing-guide.md`
- Bug Fix #1: `BILLING_BUG_FIX.md`
- Bug Fix #2: This document

---

**Status**: ✅ All configuration complete! Just restart backend and test.

Good luck! 🚀
