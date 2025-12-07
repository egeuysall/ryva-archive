'use client';

import { useState } from 'react';
import { useCompleteOnboarding, useUpdateProfile } from '../hooks/use-auth-api';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { toast } from 'sonner';
import Link from 'next/link';

interface OnboardingFlowProps {
  initialName?: string | null;
  userEmail?: string;
}

export function OnboardingFlow({ initialName, userEmail }: OnboardingFlowProps) {
  const [fullName, setFullName] = useState(initialName || '');
  const updateProfile = useUpdateProfile();
  const completeOnboarding = useCompleteOnboarding();
  const [isCompleting, setIsCompleting] = useState(false);

  async function handleComplete(skip: boolean = false) {
    setIsCompleting(true);

    try {
      // Update profile if name was provided and changed
      if (!skip && fullName && fullName !== initialName) {
        await updateProfile.mutateAsync({ full_name: fullName });
      }

      // Mark onboarding as complete
      await completeOnboarding.mutateAsync();

      toast.success('Welcome to Ryva!');

      // Wait a moment for backend to process
      await new Promise(resolve => setTimeout(resolve, 500));

      // Hard redirect to ensure fresh data
      window.location.href = '/app';
    } catch (error) {
      // If onboarding is already completed, just redirect
      const errorMessage = error instanceof Error ? error.message : 'Failed to complete onboarding';
      if (errorMessage.toLowerCase().includes('already completed')) {
        toast.success('Welcome to Ryva!');
        window.location.href = '/app';
        return;
      }

      toast.error(errorMessage);
      setIsCompleting(false);
    }
  }

  return (
    <>
      <Card>
        <CardHeader>
          <CardTitle>Welcome to Ryva</CardTitle>
          <CardDescription>Let&apos;s set up your profile to get started</CardDescription>
        </CardHeader>
        <CardContent>
          <form
            onSubmit={e => {
              e.preventDefault();
              handleComplete(false);
            }}
          >
            <div className="flex flex-col gap-6">
              <div className="grid gap-2">
                <Label htmlFor="email">Email</Label>
                <Input
                  id="email"
                  type="email"
                  value={userEmail || ''}
                  disabled
                  className="bg-muted"
                />
              </div>
              <div className="grid gap-2">
                <Label htmlFor="full_name">Full name</Label>
                <Input
                  id="full_name"
                  type="text"
                  placeholder="John Doe"
                  value={fullName}
                  onChange={e => setFullName(e.target.value)}
                  disabled={isCompleting}
                />
              </div>
              <div className="flex flex-col gap-3">
                <Button type="submit" className="w-full" disabled={isCompleting}>
                  {isCompleting ? 'Setting up...' : 'Complete setup'}
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  className="w-full"
                  disabled={isCompleting}
                  onClick={() => handleComplete(true)}
                >
                  Skip for now
                </Button>
              </div>
            </div>
          </form>
        </CardContent>
      </Card>
      <div className="text-center text-sm text-muted-foreground">
        By continuing, you agree to our{' '}
        <Link href="/terms" className="underline underline-offset-4">
          Terms of Service
        </Link>{' '}
        and{' '}
        <Link href="/privacy" className="underline underline-offset-4">
          Privacy Policy
        </Link>
        .
      </div>
    </>
  );
}
