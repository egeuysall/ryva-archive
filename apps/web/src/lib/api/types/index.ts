// Base types
export type { APIResponse, APIError } from './base';

// Auth and user types
export type {
  OrganizationMembership,
  User,
  UpdateProfileRequest,
  UpdatePreferencesRequest,
  GetMeResponse,
  UpdateProfileResponse,
  CompleteOnboardingResponse,
  GetPreferencesResponse,
  UpdatePreferencesResponse,
} from './auth';

export { organizationMembershipSchema, userSchema } from './auth';

// Organization types
export type { CreateOrganizationRequest, CreateOrganizationResponse } from './organization';

export { createOrganizationSchema } from './organization';

// Billing types
export type {
  CheckoutSessionRequest,
  CheckoutSessionResponse,
  BillingPortalRequest,
  BillingPortalResponse,
  SubscriptionStatus,
} from './billing';

export { checkoutSessionSchema, billingPortalSchema } from './billing';
