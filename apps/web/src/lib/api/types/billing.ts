import { z } from 'zod';

// Checkout session types
export interface CheckoutSessionRequest {
  organization_id: string;
  price_id: string;
  success_url: string;
  cancel_url: string;
}

export interface CheckoutSessionResponse {
  session_id: string;
  session_url: string;
}

// Setup intent types (for embedded checkout)
export interface SetupIntentRequest {
  organization_id: string;
  plan: 'personal' | 'team';
}

export interface SetupIntentResponse {
  client_secret: string;
  subscription_id?: string;
}

// Billing portal types
export interface BillingPortalRequest {
  organization_id: string;
  return_url: string;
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
  organization_id: z.string().uuid(),
  price_id: z.string().min(1),
  success_url: z.string().url(),
  cancel_url: z.string().url(),
});

export const billingPortalSchema = z.object({
  organization_id: z.string().uuid(),
  return_url: z.string().url(),
});

export const setupIntentSchema = z.object({
  organization_id: z.string().uuid(),
  plan: z.enum(['personal', 'team']),
});
