'use client';

import { useEffect, useState } from 'react';
import { useRouter, useSearchParams } from 'next/navigation';
import Link from 'next/link';
import { useQueryClient } from '@tanstack/react-query';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { authKeys } from '@/modules/auth/hooks/use-auth-api';
import { apiClient } from '@/lib/api/client';
import { CheckCircle2, Loader2, XCircle } from 'lucide-react';

interface VerifySessionResponse {
  valid: boolean;
  session_id: string;
  organization_id?: string;
  plan?: string;
  payment_status: string;
  subscription_id?: string;
  customer_email?: string;
  amount_total?: number;
  currency?: string;
}

export default function BillingSuccessPage() {
  const router = useRouter();
  const searchParams = useSearchParams();
  const queryClient = useQueryClient();

  const [isVerifying, setIsVerifying] = useState(true);
  const [isValid, setIsValid] = useState(false);
  const [sessionData, setSessionData] = useState<VerifySessionResponse | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    const verifySession = async () => {
      const sessionId = searchParams.get('session_id');

      console.log('[Billing Success] Starting session verification', {
        hasSessionId: !!sessionId,
        sessionId: sessionId || 'missing',
      });

      // If no session_id, redirect to dashboard
      if (!sessionId) {
        console.warn('[Billing Success] No session_id found, redirecting to dashboard');
        router.replace('/app');
        return;
      }

      try {
        console.log('[Billing Success] Calling API to verify session:', sessionId);

        // Verify the session via API
        const response = await apiClient.get<VerifySessionResponse>(
          `/v1/billing/session/${sessionId}`
        );

        console.log('[Billing Success] API response:', response);

        if (!response.success || !response.data) {
          throw new Error('Invalid response from server');
        }

        const data = response.data;

        console.log('[Billing Success] Session data:', {
          valid: data.valid,
          paymentStatus: data.payment_status,
          plan: data.plan,
          organizationId: data.organization_id,
        });

        // Check if session is valid and paid
        if (!data.valid || data.payment_status !== 'paid') {
          console.error('[Billing Success] Session invalid or not paid', {
            valid: data.valid,
            paymentStatus: data.payment_status,
          });
          setError('Payment not completed or session expired');
          setIsValid(false);
          setIsVerifying(false);
          // Redirect after showing error
          setTimeout(() => {
            router.replace('/app');
          }, 3000);
          return;
        }

        // Session is valid
        console.log('[Billing Success] Session verified successfully');
        setSessionData(data);
        setIsValid(true);

        // Invalidate queries to refresh user data
        queryClient.invalidateQueries({ queryKey: authKeys.me });
        queryClient.invalidateQueries({ queryKey: ['subscription'] });
        queryClient.invalidateQueries({ queryKey: ['organizations'] });
      } catch (err) {
        console.error('[Billing Success] Failed to verify session:', err);
        const errorMessage =
          err instanceof Error ? err.message : 'Failed to verify payment session';
        console.error('[Billing Success] Error details:', {
          error: err,
          message: errorMessage,
        });
        setError(errorMessage);
        setIsValid(false);
        // Redirect after showing error
        setTimeout(() => {
          router.replace('/app');
        }, 3000);
      } finally {
        setIsVerifying(false);
      }
    };

    verifySession();
  }, [searchParams, router, queryClient]);

  // Loading state
  if (isVerifying) {
    return (
      <div className="flex min-h-[80vh] items-center justify-center p-4">
        <Card className="w-full max-w-md">
          <CardHeader className="text-center">
            <div className="mx-auto mb-4 flex h-12 w-12 items-center justify-center">
              <Loader2 className="h-8 w-8 animate-spin text-primary" />
            </div>
            <CardTitle className="text-2xl">Verifying Payment...</CardTitle>
            <CardDescription className="text-base">
              Please wait while we confirm your payment.
            </CardDescription>
          </CardHeader>
        </Card>
      </div>
    );
  }

  // Error state
  if (error || !isValid) {
    return (
      <div className="flex min-h-[80vh] items-center justify-center p-4">
        <Card className="w-full max-w-md border-destructive">
          <CardHeader className="text-center">
            <div className="mx-auto mb-4 flex h-12 w-12 items-center justify-center rounded-full bg-destructive/10">
              <XCircle className="h-8 w-8 text-destructive" />
            </div>
            <CardTitle className="text-2xl text-destructive">Payment Verification Failed</CardTitle>
            <CardDescription className="text-base">
              {error || 'Unable to verify your payment. Redirecting...'}
            </CardDescription>
          </CardHeader>
          <CardContent>
            <Button asChild variant="outline" className="w-full" size="lg">
              <Link href="/app">Return to Dashboard</Link>
            </Button>
          </CardContent>
        </Card>
      </div>
    );
  }

  // Success state
  return (
    <div className="flex min-h-[80vh] items-center justify-center p-4">
      <Card>
        <CardHeader className="text-center">
          <div className="mx-auto mb-4 flex h-12 w-12 items-center justify-center rounded-full bg-primary/10">
            <CheckCircle2 className="h-8 w-8 text-primary" />
          </div>
          <CardTitle className="text-2xl">Payment Successful!</CardTitle>
          <CardDescription className="text-base">
            Your {sessionData?.plan} subscription is now active and ready to use.
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-4">
          {sessionData?.amount_total && sessionData?.currency && (
            <div className="rounded-lg bg-muted p-4 text-center">
              <p className="text-sm text-muted-foreground">Amount Paid</p>
              <p className="text-2xl font-semibold">
                {new Intl.NumberFormat('en-US', {
                  style: 'currency',
                  currency: sessionData.currency.toUpperCase(),
                }).format(sessionData.amount_total / 100)}
              </p>
            </div>
          )}
          <div className="space-y-3">
            <Button asChild className="w-full" size="lg">
              <Link href="/app/settings/billing">Go to Billing Settings</Link>
            </Button>
            <Button asChild variant="outline" className="w-full" size="lg">
              <Link href="/app">Return to Dashboard</Link>
            </Button>
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
