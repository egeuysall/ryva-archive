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
      // Invalidate user query to refresh organizations list
      queryClient.invalidateQueries({ queryKey: authKeys.me });
      queryClient.invalidateQueries({ queryKey: [ORGANIZATIONS_KEY] });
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
      queryClient.invalidateQueries({ queryKey: authKeys.me });
      queryClient.invalidateQueries({ queryKey: [ORGANIZATIONS_KEY] });
    },
  });
}

export function useUpdateOrganization() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({
      organizationId,
      data,
    }: {
      organizationId: string;
      data: Partial<CreateOrganizationRequest>;
    }) => {
      const response = await apiClient.patch<CreateOrganizationResponse>(
        `/v1/organizations/${organizationId}`,
        data
      );
      return response.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: authKeys.me });
      queryClient.invalidateQueries({ queryKey: [ORGANIZATIONS_KEY] });
    },
  });
}
