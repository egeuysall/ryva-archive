'use client';

import { useMutation, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api/client';
import type { CreateOrganizationRequest, CreateOrganizationResponse } from '@/lib/api/types';
import { authKeys } from '@/modules/auth/hooks/use-auth-api';

const ORGANIZATIONS_KEY = 'organizations';

export function useCreateOrganization() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: CreateOrganizationRequest) => {
      const response = await apiClient.post<CreateOrganizationResponse>('/v1/organizations', data);
      return response.data;
    },
    onSuccess: () => {
      // Delay invalidation to avoid immediate CORS preflight issues in dev
      setTimeout(() => {
        queryClient.invalidateQueries({ queryKey: authKeys.me });
      }, 500);
    },
  });
}

export function useDeleteOrganization() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (organizationId: string): Promise<void> => {
      await apiClient.delete(`/v1/organizations/${organizationId}`);
    },
    onSuccess: () => {
      // Delay invalidation to avoid immediate CORS preflight issues in dev
      setTimeout(() => {
        queryClient.invalidateQueries({ queryKey: authKeys.me });
      }, 500);
    },
  });
}

export function useUpdateOrganization() {
  const queryClient = useQueryClient();

  return useMutation({
    retry: 1, // Retry once on failure
    retryDelay: 1000, // Wait 1 second before retry
    mutationFn: async ({
      organizationId,
      data,
    }: {
      organizationId: string;
      data: Partial<CreateOrganizationRequest>;
    }) => {
      try {
        const response = await apiClient.patch<CreateOrganizationResponse>(
          `/v1/organizations/${organizationId}`,
          data
        );
        return response.data;
      } catch (error) {
        // Log more details about the error
        console.error('[UPDATE ORG] Mutation failed:', {
          organizationId,
          data,
          error: error instanceof Error ? error.message : error,
        });
        throw error;
      }
    },
    onSuccess: () => {
      // Delay invalidation to avoid immediate CORS preflight issues in dev
      setTimeout(() => {
        queryClient.invalidateQueries({ queryKey: authKeys.me });
      }, 500);
    },
    onError: error => {
      console.error('[UPDATE ORG] Mutation error:', error);
    },
  });
}
