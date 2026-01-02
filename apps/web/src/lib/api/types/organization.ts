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
