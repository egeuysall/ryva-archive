# 🎨 Embedded Stripe Checkout Implementation

**Date**: January 2, 2026
**Status**: ✅ **COMPLETE - Ready to Test**

---

## 🎯 What Changed

Replaced **Stripe-hosted checkout** (redirect to checkout.stripe.com) with **embedded Stripe Checkout** (checkout happens within your app).

---

## ✨ Benefits of Embedded Checkout

1. **Better UX** - Users stay on your domain throughout the payment process
2. **Consistent Branding** - Checkout matches your app's look and feel
3. **No Redirects** - Seamless in-app experience
4. **Mobile Optimized** - Responsive design that works on all devices
5. **Conversion** - Higher completion rates (no domain change)

---

## 📁 Files Created

### Frontend

#### 1. `/apps/web/src/app/(dashbord)/app/checkout/page.tsx`

Server component that:

- Validates user authentication
- Extracts query parameters (organization_id, plan)
- Renders the checkout client component

#### 2. `/apps/web/src/app/(dashbord)/app/checkout/checkout-client.tsx`

Client component with:

- Embedded Stripe Checkout form
- Plan summary sidebar
- Loading states
- Error handling
- Secure payment badge

---

## 🔄 Files Modified

### Frontend

#### 1. `/apps/web/src/modules/billing/components/upgrade-dialog.tsx`

**Changed**: Navigation instead of API call

```typescript
// Before: Created checkout session and redirected to Stripe
createCheckout({ organizationId, plan });

// After: Navigate to embedded checkout page
router.push(`/app/checkout?organization_id=${organizationId}&plan=${plan}`);
```

#### 2. `/apps/web/src/lib/api/types/billing.ts`

**Added**: `client_secret` to `CheckoutSessionResponse`

```typescript
export interface CheckoutSessionResponse {
  session_id: string;
  session_url: string;
  client_secret: string; // New field for embedded checkout
}
```

### Backend (Go API)

#### 1. `/apps/api/internal/modules/billing/dto.go`

**Added**: `ClientSecret` field to response

```go
type CreateCheckoutSessionResponse struct {
    SessionID    string `json:"session_id"`
    SessionURL   string `json:"session_url"`
    ClientSecret string `json:"client_secret"` // New
}
```

#### 2. `/apps/api/internal/modules/billing/service.go`

**Changed**: Checkout session creation mode

```go
// Before: Hosted UI mode with success/cancel URLs
params := &stripe.CheckoutSessionCreateParams{
    Mode:       stripe.String(string(stripe.CheckoutSessionModeSubscription)),
    SuccessURL: stripe.String(successURL),
    CancelURL:  stripe.String(cancelURL),
}

// After: Embedded UI mode with return URL
params := &stripe.CheckoutSessionCreateParams{
    Mode:      stripe.String(string(stripe.CheckoutSessionModeSubscription)),
    UIMode:    stripe.String("embedded"), // Enable embedded mode
    ReturnURL: stripe.String(successURL), // Single return URL
}

// Return client_secret for embedded form
return &CreateCheckoutSessionResponse{
    SessionID:    session.ID,
    SessionURL:   session.URL,
    ClientSecret: session.ClientSecret, // New
}
```

---

## 🚀 How It Works

### Flow Overview

1. **User clicks "Upgrade Plan"** in billing settings
2. **Upgrade dialog** shows plan options (Personal/Team)
3. **User selects plan** → Navigate to `/app/checkout?organization_id=xxx&plan=personal`
4. **Checkout page loads**:
   - Server validates user authentication
   - Client calls backend `/v1/billing/checkout`
   - Backend creates Stripe Checkout Session with `ui_mode: embedded`
   - Backend returns `client_secret`
5. **Embedded Checkout renders**:
   - Stripe Elements loads within the page
   - User enters payment details
   - Stripe handles validation and processing
6. **Payment completes**:
   - Stripe redirects to success page via `return_url`
   - Webhook processes subscription creation
   - User sees success message

### Architecture

```
┌─────────────────┐
│  User Interface │
│   (Billing Page)│
└────────┬────────┘
         │ Click "Upgrade"
         ↓
┌─────────────────┐
│ Upgrade Dialog  │ → Navigate to /app/checkout?org=xxx&plan=personal
└─────────────────┘
         ↓
┌─────────────────┐
│ Checkout Page   │
│ (Server)        │ → Validate auth & params
└────────┬────────┘
         │
         ↓
┌─────────────────┐
│ Checkout Client │
│ (React)         │
└────────┬────────┘
         │ Fetch client_secret
         ↓
┌─────────────────┐
│  Backend API    │ POST /v1/billing/checkout
│  (Go)           │ → Create Stripe Checkout Session (embedded mode)
└────────┬────────┘
         │ Return client_secret
         ↓
┌─────────────────┐
│ Stripe Elements │
│ (Embedded UI)   │ → User enters payment
└────────┬────────┘
         │ Payment success
         ↓
┌─────────────────┐
│  Success Page   │ ← Redirect via return_url
└─────────────────┘
         ↓
┌─────────────────┐
│ Stripe Webhook  │ → Process subscription
│ (Backend)       │ → Update database
└─────────────────┘
```

---

## 🎨 UI Features

### Checkout Page Layout

**Two-column layout** (responsive on mobile):

#### Left Sidebar:

- Back to Billing button
- Page title and description
- **Plan Summary Card**:
  - Plan name (Personal/Team)
  - Price per month
  - Feature list with checkmarks
- **Security Badge Card**:
  - Secure payment messaging
  - Encryption notice

#### Right Column:

- **Embedded Stripe Checkout**:
  - Payment form (credit card, Apple Pay, Google Pay)
  - Billing address
  - Auto-fills saved payment methods
  - Real-time validation
  - Mobile-optimized

### Loading States

1. **Initial Load**: Spinner with "Initializing secure checkout..."
2. **Stripe Form Loading**: Skeleton placeholders
3. **Processing Payment**: Button shows "Processing..." with spinner

### Error Handling

- Network errors → Alert with retry button
- Stripe errors → Inline validation messages
- Backend errors → User-friendly alert with back button

---

## 🔐 Security Features

1. **PCI Compliance**: Stripe handles all card data
2. **Client Secret**: One-time use token (can't be reused)
3. **Session Validation**: Backend verifies organization ownership
4. **Webhook Verification**: Stripe signature validation
5. **HTTPS Only**: Checkout only works on secure connection

---

## 🧪 Testing Steps

### 1. Restart Backend (Important!)

The backend needs to be restarted to load the updated Stripe integration:

```bash
# Stop current backend (Ctrl+C)
# Then restart:
cd apps/api
go run main.go
```

### 2. Hard Refresh Frontend

```bash
# Mac: Cmd + Shift + R
# Windows/Linux: Ctrl + Shift + R
```

### 3. Test the Flow

1. Navigate to **Settings → Billing**
2. Click **"Upgrade Plan"**
3. Select **Personal** or **Team**
4. Click **"Select Plan"**

**Expected**: Navigate to `/app/checkout` with embedded form

5. **Fill in payment details**:
   - Card: `4242 4242 4242 4242`
   - Expiry: `12/34`
   - CVC: `123`
   - ZIP: `12345`
   - Name: Any name

6. Click **"Pay $20"** (or $30)

**Expected**:

- ✅ Payment processes in-page (no redirect)
- ✅ Success toast appears
- ✅ Redirect to `/app/billing/success`

7. **Check Stripe CLI** terminal:

```
[200] POST .../webhooks/stripe [evt_xxx] checkout.session.completed
[200] POST .../webhooks/stripe [evt_xxx] customer.subscription.created
[200] POST .../webhooks/stripe [evt_xxx] invoice.payment_succeeded
```

8. **Verify in Billing Settings**:

- ✅ Plan shows "Personal" or "Team"
- ✅ Status shows "Active"
- ✅ Badge appears in org switcher

---

## 🎯 Key Differences: Hosted vs Embedded

| Feature            | Hosted Checkout              | Embedded Checkout          |
| ------------------ | ---------------------------- | -------------------------- |
| **Location**       | checkout.stripe.com          | Your domain                |
| **Branding**       | Stripe default               | Matches your app           |
| **URL Change**     | Yes (redirect)               | No (in-page)               |
| **Mobile**         | Separate page                | Responsive in-app          |
| **Implementation** | `session.url` redirect       | `client_secret` + Elements |
| **Return Flow**    | `success_url` / `cancel_url` | Single `return_url`        |
| **Customization**  | Limited                      | Full control of container  |
| **Loading**        | Page reload                  | Seamless                   |

---

## 📝 Environment Variables

No changes needed! Uses same configuration:

```bash
# Backend (.env)
STRIPE_SECRET_KEY=sk_test_...
STRIPE_WEBHOOK_SECRET=whsec_...
STRIPE_PERSONAL_PRICE_ID=price_...
STRIPE_TEAM_PRICE_ID=price_...
STRIPE_SUCCESS_URL=http://localhost:3000/app/billing/success
STRIPE_CANCEL_URL=... # Not used in embedded mode

# Frontend (.env)
NEXT_PUBLIC_STRIPE_PUBLISHABLE_KEY=pk_test_...
NEXT_PUBLIC_STRIPE_PRICE_PERSONAL=price_...
NEXT_PUBLIC_STRIPE_PRICE_TEAM=price_...
```

---

## 🔄 Backwards Compatibility

The backend still supports **both** modes:

- **Embedded**: If you use `client_secret` from response
- **Hosted**: If you redirect to `session_url` from response

The frontend now uses embedded mode exclusively.

---

## 🐛 Troubleshooting

### Issue: Checkout form doesn't load

**Check**:

1. Backend restarted? → Restart Go server
2. Frontend refreshed? → Hard refresh browser
3. Console errors? → Open DevTools (F12)

**Solution**: Check Network tab for `/v1/billing/checkout` response

### Issue: "Failed to initialize checkout"

**Cause**: Backend error creating session

**Check**:

- Backend logs for detailed error
- Stripe price IDs are correct
- Organization ID is valid

### Issue: Payment succeeds but subscription not created

**Check**:

1. Stripe CLI webhook listener is running
2. Webhooks show `[200]` status
3. Backend processed `checkout.session.completed` event

---

## ✅ Testing Checklist

- [ ] Restart backend server
- [ ] Hard refresh browser
- [ ] Navigate to Settings → Billing
- [ ] Click "Upgrade Plan"
- [ ] Dialog opens with plan options
- [ ] Click "Select Plan" for Personal
- [ ] Checkout page loads with embedded form
- [ ] Plan summary shows in sidebar
- [ ] Stripe form is fully loaded
- [ ] Enter test card: 4242 4242 4242 4242
- [ ] Click "Pay $20"
- [ ] Payment processes without page reload
- [ ] Success toast appears
- [ ] Redirect to success page
- [ ] Webhooks processed (check CLI)
- [ ] Plan updated in billing settings
- [ ] Badge appears in org switcher

---

## 🎉 Success Criteria

✅ **Embedded checkout working** if:

1. Form loads on your domain (not checkout.stripe.com)
2. Payment completes without leaving the page
3. Webhooks process successfully
4. Subscription activates
5. User redirects to success page
6. No console errors

---

## 📚 Resources

- **Stripe Docs**: https://stripe.com/docs/payments/checkout/embedded
- **React Stripe.js**: https://stripe.com/docs/stripe-js/react
- **Embedded Checkout**: https://stripe.com/docs/payments/checkout/embedded-checkout
- **Test Cards**: https://stripe.com/docs/testing

---

**Status**: ✅ Complete! Restart backend and test the new embedded checkout experience.

Enjoy your beautiful in-app checkout! 🎨✨
