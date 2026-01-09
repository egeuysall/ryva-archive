import { z } from 'zod';

// Organization creation schema
// Note: Slug is automatically generated from the organization name on the backend for paid plans
export const createOrganizationSchema = z.object({
  name: z.string().min(3).max(100),
  plan: z.enum(['free', 'team', 'enterprise']).default('free'),
});

export type CreateOrganizationRequest = z.infer<typeof createOrganizationSchema>;

// Organization response types
export interface CreateOrganizationResponse {
  id: string;
  name: string;
  slug: string | null;
  plan: string;
  role: string;
  created_at: string;
}

// Invitation schema
export const inviteMemberSchema = z.object({
  email: z.string().email('Please enter a valid email address'),
  role: z.enum(['owner', 'admin', 'member']),
});

export type InviteMemberRequest = z.infer<typeof inviteMemberSchema>;

// Invitation response types
export interface InviteMemberResponse {
  invitation_id: string;
  email: string;
  role: string;
  expires_at: string;
}

// Pending invitation types
export interface PendingInvitation {
  invitation_id: string;
  email: string;
  role: string;
  invited_by: string;
  invited_by_name?: string;
  invited_by_avatar?: string;
  sent_at: string;
  expires_at: string;
}

export interface ListPendingInvitationsResponse {
  invitations: PendingInvitation[];
  total: number;
}

// User invitation types (invitations received by the user)
export interface UserInvitation {
  invitation_id: string;
  organization_id: string;
  organization_name: string;
  organization_slug?: string;
  role: string;
  invited_by: string;
  invited_by_name?: string;
  invited_by_avatar?: string;
  sent_at: string;
  expires_at: string;
}

export interface ListUserInvitationsResponse {
  invitations: UserInvitation[];
  total: number;
}

export interface AcceptInvitationResponse {
  organization_id: string;
  organization_name: string;
  role: string;
  message: string;
}
