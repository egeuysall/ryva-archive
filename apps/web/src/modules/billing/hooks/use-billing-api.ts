'use client';

import { useMutation, useQuery } from '@tanstack/react-query';
import { apiClient } from '@/lib/api/client';
import type {
  CheckoutSessionRequest,
  CheckoutSessionResponse,
  BillingPortalRequest,
  BillingPortalResponse,
  SubscriptionStatus,
  APIError,
} from '@/lib/api/types';
import { toast } from 'sonner';

const BILLING_KEYS = {
  subscription: (organizationId: string) => ['billing', 'subscription', organizationId] as const,
};

interface CreateCheckoutSessionInput {
  organizationId: string;
  plan: 'personal' | 'team';
}

interface CreateBillingPortalInput {
  organizationId: string;
}

// Map plan names to Stripe price IDs
// The backend has the authoritative price IDs and will use them
// Frontend sends the plan name, backend maps to the correct price_id
const PRICE_IDS = {
  personal: process.env.NEXT_PUBLIC_STRIPE_PRICE_PERSONAL || 'price_personal',
  team: process.env.NEXT_PUBLIC_STRIPE_PRICE_TEAM || 'price_team',
};

/**
 * Hook to create a Stripe checkout session and redirect to checkout
 */
export function useCreateCheckoutSession() {
  return useMutation({
    mutationFn: async ({ organizationId, plan }: CreateCheckoutSessionInput) => {
      const successUrl = `${window.location.origin}/app/billing/success`;
      const cancelUrl = `${window.location.origin}/app/billing/cancel`;

      const requestBody: CheckoutSessionRequest = {
        organization_id: organizationId,
        price_id: PRICE_IDS[plan],
        success_url: successUrl,
        cancel_url: cancelUrl,
      };

      const response = await apiClient.post<CheckoutSessionResponse>(
        '/v1/billing/checkout',
        requestBody
      );

      if (!response.data) {
        throw new Error('No checkout session data returned');
      }

      return response.data;
    },
    onSuccess: data => {
      // Show loading toast
      toast.loading('Redirecting to checkout...', {
        duration: 3000,
      });

      // Redirect to Stripe checkout
      window.location.href = data.session_url;
    },
    onError: (error: unknown) => {
      const apiError = error as APIError;
      const errorMessage =
        apiError?.error?.message || 'Failed to create checkout session. Please try again.';
      toast.error('Checkout Error', {
        description: errorMessage,
      });
    },
  });
}

/**
 * Hook to create a Stripe billing portal session and redirect to portal
 */
export function useCreateBillingPortalSession() {
  return useMutation({
    mutationFn: async ({ organizationId }: CreateBillingPortalInput) => {
      const returnUrl = `${window.location.origin}/app/settings/organizations`;

      const requestBody: BillingPortalRequest = {
        organization_id: organizationId,
        return_url: returnUrl,
      };

      const response = await apiClient.post<BillingPortalResponse>(
        '/v1/billing/portal',
        requestBody
      );

      if (!response.data) {
        throw new Error('No billing portal session data returned');
      }

      return response.data;
    },
    onSuccess: data => {
      // Show loading toast
      toast.loading('Redirecting to billing portal...', {
        duration: 3000,
      });

      // Redirect to Stripe billing portal
      window.location.href = data.session_url;
    },
    onError: (error: unknown) => {
      const apiError = error as APIError;
      const errorMessage =
        apiError?.error?.message || 'Failed to open billing portal. Please try again.';
      toast.error('Portal Error', {
        description: errorMessage,
      });
    },
  });
}

/**
 * Hook to fetch subscription status for an organization
 */
export function useSubscriptionStatus(organizationId: string | null | undefined) {
  return useQuery({
    queryKey: BILLING_KEYS.subscription(organizationId || ''),
    queryFn: async () => {
      if (!organizationId) {
        throw new Error('Organization ID is required');
      }

      const response = await apiClient.get<SubscriptionStatus>(
        `/v1/billing/organizations/${organizationId}/subscription`
      );

      return response.data;
    },
    enabled: !!organizationId,
    staleTime: 1000 * 60 * 5, // 5 minutes
    refetchOnWindowFocus: true,
    retry: (failureCount, error: unknown) => {
      // Don't retry on 404 (no subscription found)
      const apiError = error as APIError;
      if (apiError?.error?.code === 'NOT_FOUND') {
        return false;
      }
      return failureCount < 2;
    },
  });
}

/**
 * Hook to cancel a subscription
 */
export function useCancelSubscription() {
  return useMutation({
    mutationFn: async ({
      organizationId,
      cancelAtPeriodEnd = true,
    }: {
      organizationId: string;
      cancelAtPeriodEnd?: boolean;
    }) => {
      const response = await apiClient.post<{
        id: string;
        status: string;
        cancel_at_period_end: boolean;
        current_period_end: string;
      }>(`/v1/billing/organizations/${organizationId}/subscription/cancel`, {
        cancel_at_period_end: cancelAtPeriodEnd,
      });

      return response.data;
    },
    onSuccess: data => {
      if (data?.cancel_at_period_end) {
        toast.success('Subscription Canceled', {
          description: `Your subscription will be canceled at the end of the current billing period.`,
        });
      } else {
        toast.success('Subscription Reactivated', {
          description: 'Your subscription will continue as normal.',
        });
      }
    },
    onError: (error: unknown) => {
      const apiError = error as APIError;
      const errorMessage =
        apiError?.error?.message || 'Failed to cancel subscription. Please try again.';
      toast.error('Cancellation Error', {
        description: errorMessage,
      });
    },
  });
}

export { BILLING_KEYS };
