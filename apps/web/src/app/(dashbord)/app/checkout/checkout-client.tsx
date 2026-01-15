'use client';

import { useEffect, useState } from 'react';
import { EmbeddedCheckoutProvider, EmbeddedCheckout } from '@stripe/react-stripe-js';
import { loadStripe } from '@stripe/stripe-js';
import { Button } from '@/components/ui/button';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { ArrowLeft } from 'lucide-react';
import { toast } from 'sonner';
import { apiClient } from '@/lib/api/client';
import Link from 'next/link';

interface CheckoutClientProps {
  organizationId: string;
  plan: 'personal' | 'team';
}

interface CheckoutSessionResponse {
  session_id: string;
  client_secret: string;
  session_url: string;
  instant_update?: boolean;
}

// Initialize Stripe - must be outside component to avoid recreating
const stripePromise = (() => {
  const key = process.env.NEXT_PUBLIC_STRIPE_PUBLISHABLE_KEY;
  if (!key) {
    console.error('Stripe publishable key is missing');
    return null;
  }
  return loadStripe(key);
})();

export function CheckoutClient({ organizationId, plan }: CheckoutClientProps) {
  const [clientSecret, setClientSecret] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const fetchClientSecret = async () => {
      try {
        setIsLoading(true);
        setError(null);

        // Call backend to create embedded checkout session
        const response = await apiClient.post<CheckoutSessionResponse>('/v1/billing/checkout', {
          organization_id: organizationId,
          price_id:
            plan === 'personal'
              ? process.env.NEXT_PUBLIC_STRIPE_PRICE_PERSONAL
              : process.env.NEXT_PUBLIC_STRIPE_PRICE_TEAM,
          success_url: `${window.location.origin}/app/billing/success?session_id={CHECKOUT_SESSION_ID}`,
          cancel_url: `${window.location.origin}/app/checkout?organization_id=${organizationId}&plan=${plan}`,
        });

        // Check if this is an instant update (downgrade without checkout)
        if (response.data?.instant_update) {
          // Downgrade was scheduled at period end, show confirmation
          toast.success('Plan Change Scheduled', {
            description:
              'Your plan will be downgraded at the end of your current billing period. You can continue using your current plan until then.',
            duration: 5000,
          });
          // Redirect to billing settings
          setTimeout(() => {
            window.location.href = `/app/settings/billing?organization_id=${organizationId}`;
          }, 1500);
          return;
        }

        if (!response.data?.client_secret) {
          throw new Error('Failed to initialize checkout');
        }

        setClientSecret(response.data.client_secret);
      } catch (err: unknown) {
        const errorMsg =
          (err as { error?: { message?: string } })?.error?.message ||
          'Failed to load checkout. Please try again.';
        setError(errorMsg);

        // Show a more user-friendly toast message for common errors
        if (errorMsg.includes('already subscribed')) {
          toast.info('Already Subscribed', {
            description: errorMsg,
          });
        } else {
          toast.error('Checkout Error', {
            description: errorMsg,
          });
        }
      } finally {
        setIsLoading(false);
      }
    };

    fetchClientSecret();
  }, [organizationId, plan]);

  if (isLoading) {
    return (
      <div className="mx-auto w-full max-w-6xl space-y-6 py-8">
        {/* Header Skeleton */}
        <div className="flex items-center justify-between">
          <div className="h-9 w-32 animate-pulse rounded-md bg-muted" />
          <div className="h-4 w-48 animate-pulse rounded bg-muted" />
        </div>

        {/* Checkout Form Skeleton */}
        <div className="w-full space-y-6 rounded-lg border bg-card p-8">
          {/* Logo/Header */}
          <div className="flex items-center justify-between border-b pb-6">
            <div className="h-8 w-24 animate-pulse rounded bg-muted" />
            <div className="h-6 w-20 animate-pulse rounded bg-muted" />
          </div>

          {/* Contact Information */}
          <div className="space-y-3">
            <div className="h-5 w-32 animate-pulse rounded bg-muted" />
            <div className="h-10 w-full animate-pulse rounded-md bg-muted" />
          </div>

          {/* Payment Details */}
          <div className="space-y-3">
            <div className="h-5 w-40 animate-pulse rounded bg-muted" />
            <div className="h-10 w-full animate-pulse rounded-md bg-muted" />
            <div className="grid grid-cols-2 gap-4">
              <div className="h-10 animate-pulse rounded-md bg-muted" />
              <div className="h-10 animate-pulse rounded-md bg-muted" />
            </div>
          </div>

          {/* Billing Address */}
          <div className="space-y-3">
            <div className="h-5 w-36 animate-pulse rounded bg-muted" />
            <div className="h-10 w-full animate-pulse rounded-md bg-muted" />
            <div className="grid grid-cols-2 gap-4">
              <div className="h-10 animate-pulse rounded-md bg-muted" />
              <div className="h-10 animate-pulse rounded-md bg-muted" />
            </div>
          </div>

          {/* Order Summary */}
          <div className="space-y-3 rounded-lg bg-muted/50 p-4">
            <div className="flex justify-between">
              <div className="h-4 w-24 animate-pulse rounded bg-muted" />
              <div className="h-4 w-16 animate-pulse rounded bg-muted" />
            </div>
            <div className="flex justify-between">
              <div className="h-4 w-20 animate-pulse rounded bg-muted" />
              <div className="h-4 w-12 animate-pulse rounded bg-muted" />
            </div>
            <div className="flex justify-between border-t pt-3">
              <div className="h-5 w-16 animate-pulse rounded bg-muted" />
              <div className="h-5 w-20 animate-pulse rounded bg-muted" />
            </div>
          </div>

          {/* Submit Button */}
          <div className="h-12 w-full animate-pulse rounded-md bg-primary/20" />

          {/* Footer Text */}
          <div className="flex items-center justify-center gap-2">
            <div className="h-3 w-48 animate-pulse rounded bg-muted" />
          </div>
        </div>
      </div>
    );
  }

  if (error || !clientSecret) {
    return (
      <div className="mx-auto flex min-h-[70vh] w-full max-w-2xl items-center justify-center py-8">
        <div className="w-full space-y-6">
          <Alert variant="destructive">
            <AlertDescription>{error || 'Failed to initialize checkout'}</AlertDescription>
          </Alert>
          <div className="flex gap-4">
            <Button variant="outline" asChild>
              <Link href="/app/settings/billing">
                <ArrowLeft className="mr-2 h-4 w-4" />
                Back to Billing
              </Link>
            </Button>
            <Button
              onClick={() => {
                setIsLoading(true);
                setError(null);
                window.location.reload();
              }}
            >
              Try Again
            </Button>
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="mx-auto w-full space-y-6 py-8">
      {/* Back Button */}
      <div className="flex items-center justify-between">
        <Button variant="ghost" size="sm" asChild>
          <Link href="/app/settings/billing">
            <ArrowLeft className="mr-2 h-4 w-4" />
            Back to Billing
          </Link>
        </Button>
      </div>

      {/* Embedded Checkout Form - Full Width */}
      <div className="w-full overflow-hidden rounded-lg border bg-card p-8">
        <EmbeddedCheckoutProvider stripe={stripePromise} options={{ clientSecret }}>
          <EmbeddedCheckout />
        </EmbeddedCheckoutProvider>
      </div>
    </div>
  );
}
