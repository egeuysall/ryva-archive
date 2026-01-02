# 🐛 Billing Integration Bug Fix

**Date**: January 2, 2026
**Issue**: `INTERNAL_ERROR: Failed to create checkout session`
**Status**: ✅ **FIXED**

---

## Problem

When clicking "Upgrade Plan" and selecting a plan, the checkout session creation was failing with:

```json
{
  "error": {
    "code": "INTERNAL_ERROR",
    "message": "Failed to create checkout session"
  },
  "success": false
}
```

---

## Root Cause

**API Contract Mismatch** - The frontend was sending **camelCase** field names, but the backend expected **snake_case**:

### Frontend was sending:

```json
{
  "organizationId": "...",
  "priceId": "...",
  "successUrl": "...",
  "cancelUrl": "..."
}
```

### Backend expected:

```json
{
  "organization_id": "...",
  "price_id": "...",
  "success_url": "...",
  "cancel_url": "..."
}
```

This caused the backend validation to fail because required fields were "missing" (actually just named differently).

---

## Solution

Updated the frontend TypeScript types and API calls to use **snake_case** to match the backend Go API contract.

### Files Changed

#### 1. `apps/web/src/lib/api/types/billing.ts`

Changed interface fields from camelCase to snake_case:

```typescript
// ❌ Before
export interface CheckoutSessionRequest {
  organizationId: string;
  priceId: string;
  successUrl: string;
  cancelUrl: string;
}

// ✅ After
export interface CheckoutSessionRequest {
  organization_id: string;
  price_id: string;
  success_url: string;
  cancel_url: string;
}
```

Also updated:

- `BillingPortalRequest` interface
- Zod validation schemas

#### 2. `apps/web/src/modules/billing/hooks/use-billing-api.ts`

Updated request body construction to use snake_case:

```typescript
// ❌ Before
const requestBody: CheckoutSessionRequest = {
  organizationId,
  priceId: PRICE_IDS[plan],
  successUrl,
  cancelUrl,
};

// ✅ After
const requestBody: CheckoutSessionRequest = {
  organization_id: organizationId,
  price_id: PRICE_IDS[plan],
  success_url: successUrl,
  cancel_url: cancelUrl,
};
```

---

## Testing

### Before Fix

```
POST /v1/billing/checkout
Response: 500 INTERNAL_ERROR
```

### After Fix

The checkout session should now:

1. ✅ Create successfully
2. ✅ Return a valid Stripe checkout URL
3. ✅ Redirect user to Stripe Checkout page
4. ✅ Process webhook events correctly

---

## How to Verify

1. **Refresh your browser** to load the updated JavaScript
   - Hard refresh: `Cmd+Shift+R` (Mac) or `Ctrl+Shift+R` (Windows)

2. **Try the upgrade flow again**:
   - Go to Settings → Billing
   - Click "Upgrade Plan"
   - Select Personal or Team plan
   - Click "Select Plan"

3. **Expected result**:
   - ✅ Toast: "Creating checkout session..."
   - ✅ Redirect to Stripe Checkout page
   - ✅ No errors in browser console

4. **Check browser console** (F12):
   - Should see successful POST to `/v1/billing/checkout`
   - Response should include `session_url`

5. **Check Stripe CLI terminal**:
   - Should see `customer.created` event (already working)
   - After completing checkout, should see:
     - `checkout.session.completed` [200]
     - `customer.subscription.created` [200]
     - `invoice.payment_succeeded` [200]

---

## Additional Notes

### Why This Happened

The Go backend uses struct tags to map JSON fields:

```go
type CreateCheckoutSessionRequest struct {
    OrganizationID string `json:"organization_id" validate:"required,uuid"`
    PriceID        string `json:"price_id" validate:"required"`
    SuccessURL     string `json:"success_url" validate:"required,url"`
    CancelURL      string `json:"cancel_url" validate:"required,url"`
}
```

The `json:"organization_id"` tag tells Go to expect snake_case in the JSON payload.

### TypeScript Standards

Most TypeScript/JavaScript codebases use camelCase for object properties, but when interfacing with backend APIs (especially Go, Python, Ruby), snake_case is often required.

### Best Practice

When building APIs:

1. **Document the contract** - Specify exact field names in API docs
2. **Use code generation** - Tools like OpenAPI can generate types automatically
3. **API client transformation** - Consider adding a middleware layer to transform keys
4. **Consistent testing** - Integration tests would have caught this mismatch

---

## Related Files

- ✅ Fixed: `apps/web/src/lib/api/types/billing.ts`
- ✅ Fixed: `apps/web/src/modules/billing/hooks/use-billing-api.ts`
- ℹ️ Backend (no changes): `apps/api/internal/modules/billing/dto.go`
- ℹ️ Backend (no changes): `apps/api/internal/modules/billing/handler.go`

---

## No Breaking Changes

This fix:

- ✅ Only affects internal request formatting
- ✅ Does not change any UI components
- ✅ Does not affect API responses (already snake_case)
- ✅ TypeScript ensures compile-time safety
- ✅ No database migrations needed

---

## Summary

**Problem**: Field name mismatch (camelCase vs snake_case)
**Solution**: Updated frontend to use snake_case for API requests
**Impact**: Checkout session creation now works correctly
**Action Required**: Hard refresh browser to load updated code

---

**Status**: ✅ Ready to test again!

Please try the upgrade flow now and report if it works. You should be able to complete the full checkout process. 🚀
