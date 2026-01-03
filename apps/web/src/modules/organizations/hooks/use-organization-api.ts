'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api/client';
import type {
  CreateOrganizationRequest,
  CreateOrganizationResponse,
  InviteMemberRequest,
  InviteMemberResponse,
  ListPendingInvitationsResponse,
  ListUserInvitationsResponse,
  AcceptInvitationResponse,
} from '@/lib/api/types';
import { authKeys } from '@/modules/auth/hooks/use-auth-api';

const ORGANIZATIONS_KEY = 'organizations';
const INVITATIONS_KEY = 'invitations';
const USER_INVITATIONS_KEY = 'user-invitations';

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

export function useInviteMember() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({
      organizationId,
      data,
    }: {
      organizationId: string;
      data: InviteMemberRequest;
    }) => {
      const response = await apiClient.post<InviteMemberResponse>(
        `/v1/organizations/${organizationId}/invitations`,
        data
      );
      return response.data;
    },
    onSuccess: () => {
      // Invalidate queries to refresh organization members list
      setTimeout(() => {
        queryClient.invalidateQueries({ queryKey: [ORGANIZATIONS_KEY] });
      }, 500);
    },
  });
}

export function useListPendingInvitations(organizationId: string) {
  return useQuery({
    queryKey: [ORGANIZATIONS_KEY, organizationId, INVITATIONS_KEY],
    queryFn: async () => {
      const response = await apiClient.get<ListPendingInvitationsResponse>(
        `/v1/organizations/${organizationId}/invitations`
      );
      return response.data;
    },
    enabled: !!organizationId,
  });
}

export function useCancelInvitation() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({
      organizationId,
      invitationId,
    }: {
      organizationId: string;
      invitationId: string;
    }) => {
      await apiClient.delete(`/v1/organizations/${organizationId}/invitations/${invitationId}`);
    },
    onSuccess: (_data, variables) => {
      // Invalidate invitations list to refresh
      setTimeout(() => {
        queryClient.invalidateQueries({
          queryKey: [ORGANIZATIONS_KEY, variables.organizationId, INVITATIONS_KEY],
        });
      }, 100);
    },
  });
}

export function useResendInvitation() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async ({
      organizationId,
      invitationId,
    }: {
      organizationId: string;
      invitationId: string;
    }) => {
      const response = await apiClient.post<InviteMemberResponse>(
        `/v1/organizations/${organizationId}/invitations/${invitationId}/resend`
      );
      return response.data;
    },
    onSuccess: (_data, variables) => {
      // Invalidate invitations list to refresh
      setTimeout(() => {
        queryClient.invalidateQueries({
          queryKey: [ORGANIZATIONS_KEY, variables.organizationId, INVITATIONS_KEY],
        });
      }, 100);
    },
  });
}

export function useListUserInvitations() {
  return useQuery({
    queryKey: [USER_INVITATIONS_KEY],
    queryFn: async () => {
      const response = await apiClient.get<ListUserInvitationsResponse>('/v1/invitations');
      return response.data;
    },
  });
}

export function useAcceptInvitation() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (invitationId: string) => {
      const response = await apiClient.post<AcceptInvitationResponse>(
        `/v1/invitations/${invitationId}/accept`
      );
      return response.data;
    },
    onSuccess: () => {
      // Invalidate queries to refresh
      setTimeout(() => {
        queryClient.invalidateQueries({ queryKey: [USER_INVITATIONS_KEY] });
        queryClient.invalidateQueries({ queryKey: authKeys.me });
      }, 100);
    },
  });
}

export function useDeclineInvitation() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (invitationId: string) => {
      await apiClient.post(`/v1/invitations/${invitationId}/decline`);
    },
    onSuccess: () => {
      // Invalidate queries to refresh
      setTimeout(() => {
        queryClient.invalidateQueries({ queryKey: [USER_INVITATIONS_KEY] });
      }, 100);
    },
  });
}
