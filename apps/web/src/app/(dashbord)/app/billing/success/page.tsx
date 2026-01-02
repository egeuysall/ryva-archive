'use client';

import { useEffect } from 'react';
import { CheckCircle } from 'lucide-react';
import Link from 'next/link';
import { useQueryClient } from '@tanstack/react-query';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { authKeys } from '@/modules/auth/hooks/use-auth-api';

export default function BillingSuccessPage() {
  const queryClient = useQueryClient();

  useEffect(() => {
    // Invalidate user data to refresh organization plan
    queryClient.invalidateQueries({ queryKey: authKeys.me });

    // Also invalidate any subscription queries
    queryClient.invalidateQueries({ queryKey: ['subscription'] });
  }, [queryClient]);

  return (
    <div className="flex min-h-[80vh] items-center justify-center p-4">
      <Card className="w-full max-w-md">
        <CardHeader className="text-center">
          <div className="mx-auto mb-4 flex h-16 w-16 items-center justify-center rounded-full bg-green-100 dark:bg-green-900/20">
            <CheckCircle className="h-8 w-8 text-green-600 dark:text-green-400" />
          </div>
          <CardTitle className="text-2xl">Payment Successful!</CardTitle>
          <CardDescription className="text-base">
            Your subscription is now active and ready to use.
          </CardDescription>
        </CardHeader>
        <CardContent className="space-y-3">
          <Button asChild className="w-full" size="lg">
            <Link href="/app/settings/billing">Go to Billing Settings</Link>
          </Button>
          <Button asChild variant="outline" className="w-full" size="lg">
            <Link href="/app">Return to Dashboard</Link>
          </Button>
        </CardContent>
      </Card>
    </div>
  );
}
