import { z } from 'zod';

// Organization creation schema
export const createOrganizationSchema = z.object({
  name: z.string().min(3).max(100),
  slug: z
    .string()
    .min(3)
    .max(63)
    .regex(/^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$/)
    .optional(),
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
