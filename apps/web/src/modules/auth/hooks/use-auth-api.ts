import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { apiClient } from '@/lib/api/client';
import type {
  GetMeResponse,
  UpdateProfileRequest,
  UpdateProfileResponse,
  CompleteOnboardingResponse,
  GetPreferencesResponse,
  UpdatePreferencesRequest,
  UpdatePreferencesResponse,
} from '@/lib/api/types';

// Query keys
export const authKeys = {
  me: ['auth', 'me'] as const,
  preferences: ['auth', 'preferences'] as const,
};

// Get current user profile with organizations
export function useUser(options?: { enabled?: boolean }) {
  return useQuery({
    queryKey: authKeys.me,
    queryFn: async () => {
      const res = await apiClient.get<GetMeResponse>('/v1/auth/me');
      if (!res.success || !res.data) {
        throw new Error(res.error?.message || 'Failed to fetch user');
      }
      return res.data;
    },
    retry: false,
    enabled: options?.enabled ?? true,
  });
}

// Update user profile (name and/or avatar)
export function useUpdateProfile() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: UpdateProfileRequest) => {
      const res = await apiClient.patch<UpdateProfileResponse>('/v1/auth/profile', data);
      if (!res.success || !res.data) {
        throw new Error(res.error?.message || 'Failed to update profile');
      }
      return res.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: authKeys.me });
    },
  });
}

// Complete onboarding (once only)
export function useCompleteOnboarding() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async () => {
      const res = await apiClient.post<CompleteOnboardingResponse>('/v1/auth/onboarding/complete');
      if (!res.success || !res.data) {
        throw new Error(res.error?.message || 'Failed to complete onboarding');
      }
      return res.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: authKeys.me });
    },
  });
}

// Get user preferences
export function usePreferences() {
  return useQuery({
    queryKey: authKeys.preferences,
    queryFn: async () => {
      const res = await apiClient.get<GetPreferencesResponse>('/v1/auth/preferences');
      if (!res.success || !res.data) {
        throw new Error(res.error?.message || 'Failed to fetch preferences');
      }
      return res.data;
    },
  });
}

// Update user preferences (replaces all)
export function useUpdatePreferences() {
  const queryClient = useQueryClient();

  return useMutation({
    mutationFn: async (data: UpdatePreferencesRequest) => {
      const res = await apiClient.put<UpdatePreferencesResponse>('/v1/auth/preferences', data);
      if (!res.success || !res.data) {
        throw new Error(res.error?.message || 'Failed to update preferences');
      }
      return res.data;
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: authKeys.preferences });
      queryClient.invalidateQueries({ queryKey: authKeys.me });
    },
  });
}
