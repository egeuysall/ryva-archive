'use client';

import { useEffect, useState } from 'react';
import { EmbeddedCheckoutProvider, EmbeddedCheckout } from '@stripe/react-stripe-js';
import { loadStripe } from '@stripe/stripe-js';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Alert, AlertDescription } from '@/components/ui/alert';
import { Loader2, ArrowLeft, CheckCircle2 } from 'lucide-react';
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

const PLAN_DETAILS = {
  personal: {
    name: 'Personal Plan',
    price: '$20',
    interval: 'month',
    features: [
      '100 GB storage',
      '10 GB bandwidth per month',
      'Unlimited projects',
      'Email support',
    ],
  },
  team: {
    name: 'Team Plan',
    price: '$30',
    interval: 'month',
    features: [
      '500 GB storage',
      '50 GB bandwidth per month',
      'Unlimited projects',
      'Unlimited team members',
      'Priority support',
      'Advanced collaboration tools',
    ],
  },
};

export function CheckoutClient({ organizationId, plan }: CheckoutClientProps) {
  const [clientSecret, setClientSecret] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);

  const planDetails = PLAN_DETAILS[plan];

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
          success_url: `${window.location.origin}/app/billing/success?organization_id=${organizationId}`,
          cancel_url: `${window.location.origin}/app/checkout?organization_id=${organizationId}&plan=${plan}`,
        });

        if (!response.data?.client_secret) {
          throw new Error('Failed to initialize checkout');
        }

        setClientSecret(response.data.client_secret);
      } catch (err: unknown) {
        const errorMsg =
          (err as { error?: { message?: string } })?.error?.message ||
          'Failed to load checkout. Please try again.';
        setError(errorMsg);
        toast.error('Checkout Error', {
          description: errorMsg,
        });
      } finally {
        setIsLoading(false);
      }
    };

    fetchClientSecret();
  }, [organizationId, plan]);

  if (isLoading) {
    return (
      <div className="flex min-h-[600px] items-center justify-center">
        <div className="text-center">
          <Loader2 className="mx-auto h-12 w-12 animate-spin text-primary" />
          <p className="mt-4 text-lg font-medium">Initializing secure checkout...</p>
          <p className="mt-2 text-sm text-muted-foreground">This will only take a moment</p>
        </div>
      </div>
    );
  }

  if (error || !clientSecret) {
    return (
      <div className="mx-auto max-w-2xl space-y-6">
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
    );
  }

  return (
    <div className="grid gap-8 lg:grid-cols-4">
      {/* Plan Summary Sidebar */}
      <div className="lg:col-span-1">
        <div className="sticky top-8 space-y-6">
          <div>
            <Button variant="ghost" size="sm" asChild className="mb-4">
              <Link href="/app/settings/billing">
                <ArrowLeft className="mr-2 h-4 w-4" />
                Back to Billing
              </Link>
            </Button>
            <h1 className="text-2xl font-bold">Complete Your Subscription</h1>
            <p className="mt-2 text-sm text-muted-foreground">Secure checkout powered by Stripe</p>
          </div>

          <Card>
            <CardHeader>
              <CardTitle>{planDetails.name}</CardTitle>
              <CardDescription>
                <span className="text-2xl font-bold text-foreground">{planDetails.price}</span>
                <span className="text-muted-foreground">/{planDetails.interval}</span>
              </CardDescription>
            </CardHeader>
            <CardContent>
              <div className="space-y-3">
                <p className="text-sm font-medium">What&apos;s included:</p>
                <ul className="space-y-2">
                  {planDetails.features.map((feature, index) => (
                    <li key={index} className="flex items-start gap-2 text-sm">
                      <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0 text-green-600 dark:text-green-500" />
                      <span>{feature}</span>
                    </li>
                  ))}
                </ul>
              </div>
            </CardContent>
          </Card>

          <Card className="border-muted bg-muted/50">
            <CardContent className="pt-6">
              <div className="space-y-2 text-sm">
                <p className="font-medium">Secure Payment</p>
                <p className="text-muted-foreground">
                  Your payment information is encrypted and secure. We never see or store your card
                  details.
                </p>
              </div>
            </CardContent>
          </Card>
        </div>
      </div>

      {/* Embedded Checkout Form - Full Desktop Width */}
      <div className="lg:col-span-3">
        <div className="w-full min-w-[600px] lg:min-w-0">
          <EmbeddedCheckoutProvider stripe={stripePromise} options={{ clientSecret }}>
            <EmbeddedCheckout />
          </EmbeddedCheckoutProvider>
        </div>
      </div>
    </div>
  );
}
