'use client';

import { useState } from 'react';
import { useCompleteOnboarding, useUpdateProfile, authKeys } from '../hooks/use-auth-api';
import { useCreateOrganization } from '@/modules/organizations/hooks/use-organization-api';
import { useQueryClient } from '@tanstack/react-query';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { toast } from 'sonner';
import Link from 'next/link';
import { Loader2 } from 'lucide-react';

interface OnboardingFlowProps {
  initialName?: string | null;
  userEmail?: string;
}

type OnboardingStep = 'profile' | 'workspace';

export function OnboardingFlow({ initialName, userEmail }: OnboardingFlowProps) {
  const [step, setStep] = useState<OnboardingStep>('profile');
  const [fullName, setFullName] = useState(initialName || '');
  const [workspaceName, setWorkspaceName] = useState('');

  const queryClient = useQueryClient();
  const updateProfile = useUpdateProfile();
  const createOrganization = useCreateOrganization();
  const completeOnboarding = useCompleteOnboarding();
  const [isCompleting, setIsCompleting] = useState(false);

  async function handleProfileStep(skip: boolean = false) {
    setIsCompleting(true);

    try {
      // Update profile if name was provided and changed
      if (!skip && fullName && fullName !== initialName) {
        await updateProfile.mutateAsync({ full_name: fullName });
      }

      // Move to workspace creation step
      setStep('workspace');
      setIsCompleting(false);
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : 'Failed to update profile';
      toast.error(errorMessage);
      setIsCompleting(false);
    }
  }

  async function handleWorkspaceStep(skip: boolean = false) {
    setIsCompleting(true);

    try {
      // Create organization if name was provided
      if (!skip && workspaceName.trim()) {
        const newOrg = await createOrganization.mutateAsync({
          name: workspaceName.trim(),
          plan: 'free',
        });

        // Invalidate user query to ensure fresh data
        await queryClient.invalidateQueries({ queryKey: authKeys.me });

        // Set localStorage to activate the newly created organization
        if (newOrg) {
          localStorage.setItem('ryva:active-org-id', newOrg.id);
        }
      }

      // Mark onboarding as complete
      await completeOnboarding.mutateAsync();

      toast.success('Welcome to Ryva!', {
        description: skip ? undefined : 'Your workspace has been created.',
      });

      // Wait a moment before redirect
      await new Promise(resolve => setTimeout(resolve, 300));

      // Hard redirect to ensure fresh data
      window.location.href = '/app';
    } catch (error) {
      // If onboarding is already completed, just redirect
      const errorMessage = error instanceof Error ? error.message : 'Failed to complete setup';
      if (errorMessage.toLowerCase().includes('already completed')) {
        toast.success('Welcome to Ryva!');
        window.location.href = '/app';
        return;
      }

      // Show specific error message
      toast.error('Setup failed', {
        description: errorMessage,
      });
      setIsCompleting(false);
    }
  }

  if (step === 'profile') {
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
                handleProfileStep(false);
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
                    autoFocus
                  />
                </div>
                <div className="flex flex-col gap-3">
                  <Button type="submit" className="w-full" disabled={isCompleting}>
                    {isCompleting ? (
                      <>
                        <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                        Setting up...
                      </>
                    ) : (
                      'Continue'
                    )}
                  </Button>
                  <Button
                    type="button"
                    variant="outline"
                    className="w-full"
                    disabled={isCompleting}
                    onClick={() => handleProfileStep(true)}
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

  return (
    <>
      <Card>
        <CardHeader>
          <CardTitle>Create Your Workspace</CardTitle>
          <CardDescription>
            Give your workspace a name. This could be your company, team, or project name.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <form
            onSubmit={e => {
              e.preventDefault();
              handleWorkspaceStep(false);
            }}
          >
            <div className="flex flex-col gap-6">
              <div className="grid gap-2">
                <Label htmlFor="workspace_name">Workspace name</Label>
                <Input
                  id="workspace_name"
                  type="text"
                  placeholder="Acme Inc."
                  value={workspaceName}
                  onChange={e => setWorkspaceName(e.target.value)}
                  disabled={isCompleting}
                  autoFocus
                  minLength={3}
                  maxLength={100}
                />
                <p className="text-sm text-muted-foreground">
                  You&apos;ll be on the free plan. You can invite team members and upgrade later.
                </p>
              </div>
              <div className="flex flex-col gap-3">
                <Button
                  type="submit"
                  className="w-full"
                  disabled={isCompleting || !workspaceName.trim()}
                >
                  {isCompleting ? (
                    <>
                      <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                      Creating workspace...
                    </>
                  ) : (
                    'Complete setup'
                  )}
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  className="w-full"
                  disabled={isCompleting}
                  onClick={() => handleWorkspaceStep(true)}
                >
                  Skip for now
                </Button>
              </div>
            </div>
          </form>
        </CardContent>
      </Card>
      <div className="text-center">
        <Button
          variant="ghost"
          size="sm"
          onClick={() => {
            setStep('profile');
            setWorkspaceName('');
          }}
          disabled={isCompleting}
          className="text-muted-foreground"
        >
          ← Back
        </Button>
      </div>
    </>
  );
}
