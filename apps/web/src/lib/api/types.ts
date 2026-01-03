// This file re-exports all types from the organized structure for backward compatibility
// All types are now organized in separate files under ./types/

export type {
  // Base types
  APIResponse,
  APIError,
} from './types/base';

export type {
  // Auth types
  OrganizationMembership,
  User,
  UpdateProfileRequest,
  UpdatePreferencesRequest,
  GetMeResponse,
  UpdateProfileResponse,
  CompleteOnboardingResponse,
  GetPreferencesResponse,
  UpdatePreferencesResponse,
} from './types/auth';

export type {
  // Organization types
  CreateOrganizationRequest,
  CreateOrganizationResponse,
  InviteMemberRequest,
  InviteMemberResponse,
  PendingInvitation,
  ListPendingInvitationsResponse,
  UserInvitation,
  ListUserInvitationsResponse,
  AcceptInvitationResponse,
} from './types/organization';

export type {
  // Billing types
  CheckoutSessionRequest,
  CheckoutSessionResponse,
  BillingPortalRequest,
  BillingPortalResponse,
  SubscriptionStatus,
} from './types/billing';

// Zod schemas
export { organizationMembershipSchema, userSchema } from './types/auth';
export { createOrganizationSchema, inviteMemberSchema } from './types/organization';
export { checkoutSessionSchema, billingPortalSchema } from './types/billing';
