import { z } from 'zod';

// Checkout session types
export interface CheckoutSessionRequest {
  organizationId: string;
  priceId: string;
  successUrl: string;
  cancelUrl: string;
}

export interface CheckoutSessionResponse {
  session_id: string;
  session_url: string;
}

// Billing portal types
export interface BillingPortalRequest {
  organizationId: string;
  returnUrl: string;
}

export interface BillingPortalResponse {
  session_url: string;
}

// Subscription types
export interface SubscriptionStatus {
  id: string;
  organization_id: string;
  plan: string;
  status: string;
  current_period_start: string;
  current_period_end: string;
  cancel_at_period_end: boolean;
  canceled_at?: string | null;
  trial_start?: string | null;
  trial_end?: string | null;
  created_at: string;
  updated_at: string;
}

// Validation schemas
export const checkoutSessionSchema = z.object({
  organizationId: z.string().uuid(),
  priceId: z.string().min(1),
  successUrl: z.string().url(),
  cancelUrl: z.string().url(),
});

export const billingPortalSchema = z.object({
  organizationId: z.string().uuid(),
  returnUrl: z.string().url(),
});
