import { z } from 'zod';

// Matches your Go APIResponse structure
export interface APIResponse<T = unknown> {
  success: boolean;
  data?: T;
  error?: {
    code: string;
    message: string;
    details?: Record<string, unknown>;
  };
  meta?: {
    request_id: string;
    timestamp: string;
  };
}

// Organization membership types
export const organizationMembershipSchema = z.object({
  organization_id: z.string().uuid(),
  organization_name: z.string(),
  organization_slug: z.string().nullable().optional(),
  organization_plan: z.string(),
  role: z.enum(['owner', 'admin', 'member']),
  joined_at: z.string(),
});

export type OrganizationMembership = z.infer<typeof organizationMembershipSchema>;

// User types matching your DB schema and API responses
export const userSchema = z.object({
  id: z.string().uuid(),
  email: z.string().email(),
  full_name: z.string().nullable().optional(),
  avatar_url: z.string().url().nullable().optional(),
  onboarding_completed: z.boolean(),
  preferences: z.record(z.string(), z.unknown()),
  created_at: z.string().optional(),
  updated_at: z.string().optional(),
  organizations: z.array(organizationMembershipSchema).optional(),
});

export type User = z.infer<typeof userSchema>;

// Request types
export interface UpdateProfileRequest {
  full_name?: string;
  avatar_url?: string;
}

export interface UpdatePreferencesRequest {
  preferences: Record<string, unknown>;
}

// Response types (for specific endpoints)
export interface GetMeResponse extends User {
  organizations: OrganizationMembership[];
}

export interface UpdateProfileResponse {
  id: string;
  email: string;
  full_name: string | null;
  avatar_url: string | null;
  updated_at: string;
}

export interface CompleteOnboardingResponse {
  id: string;
  email: string;
  onboarding_completed: boolean;
  updated_at: string;
}

export interface GetPreferencesResponse {
  preferences: Record<string, unknown>;
}

export interface UpdatePreferencesResponse {
  id: string;
  preferences: Record<string, unknown>;
  updated_at: string;
}
