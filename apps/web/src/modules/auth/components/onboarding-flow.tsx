'use client';

import { useState } from 'react';
import { useCompleteOnboarding, useUpdateProfile, authKeys } from '../hooks/use-auth-api';
import {
  useCreateOrganization,
  useInviteMember,
} from '@/modules/organizations/hooks/use-organization-api';
import { useQueryClient } from '@tanstack/react-query';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { toast } from 'sonner';
import Link from 'next/link';
import { Loader2, UserPlus, Mail, X } from 'lucide-react';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';

interface OnboardingFlowProps {
  initialName?: string | null;
  userEmail?: string;
}

type OnboardingStep = 'profile' | 'workspace' | 'team';

export function OnboardingFlow({ initialName, userEmail }: OnboardingFlowProps) {
  const [step, setStep] = useState<OnboardingStep>('profile');
  const [fullName, setFullName] = useState(initialName || '');
  const [workspaceName, setWorkspaceName] = useState('');
  const [createdOrganizationId, setCreatedOrganizationId] = useState<string | null>(null);
  const [invitedMembers, setInvitedMembers] = useState<string[]>([]);
  const [invitationEmail, setInvitationEmail] = useState('');
  const [invitationRole, setInvitationRole] = useState<'member' | 'admin' | 'owner'>('member');

  const queryClient = useQueryClient();
  const updateProfile = useUpdateProfile();
  const createOrganization = useCreateOrganization();
  const inviteMember = useInviteMember();
  const completeOnboarding = useCompleteOnboarding();
  const [isCompleting, setIsCompleting] = useState(false);
  const [isInviting, setIsInviting] = useState(false);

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
          setCreatedOrganizationId(newOrg.id);
        }
      }

      // Move to team invitation step
      setStep('team');
      setIsCompleting(false);
    } catch (error) {
      const errorMessage = error instanceof Error ? error.message : 'Failed to create workspace';
      toast.error(errorMessage);
      setIsCompleting(false);
    }
  }

  const handleAddInvitation = () => {
    if (invitationEmail.trim() && !invitedMembers.includes(invitationEmail.trim())) {
      setInvitedMembers([...invitedMembers, invitationEmail.trim()]);
      setInvitationEmail('');
    }
  };

  const handleRemoveInvitation = (email: string) => {
    setInvitedMembers(invitedMembers.filter(e => e !== email));
  };

  async function handleTeamStep(skip: boolean = false) {
    setIsCompleting(true);

    try {
      // If we have invited members and an organization ID, send invitations
      if (!skip && invitedMembers.length > 0 && createdOrganizationId) {
        setIsInviting(true);

        // Send invitations for all invited members
        for (const email of invitedMembers) {
          await inviteMember.mutateAsync({
            organizationId: createdOrganizationId,
            data: {
              email,
              role: invitationRole,
            },
          });
        }

        setIsInviting(false);
      }

      // Mark onboarding as complete
      await completeOnboarding.mutateAsync();

      toast.success('Welcome to Ryva!', {
        description:
          invitedMembers.length > 0
            ? `${invitedMembers.length} invitation(s) sent to your team members.`
            : 'Your workspace is ready.',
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
      setIsInviting(false);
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

  if (step === 'team') {
    return (
      <>
        <Card>
          <CardHeader>
            <CardTitle>Invite Your Team</CardTitle>
            <CardDescription>
              Invite team members to collaborate in your workspace. You can skip this step and
              invite them later.
            </CardDescription>
          </CardHeader>
          <CardContent>
            <div className="flex flex-col gap-6">
              <div className="grid gap-4">
                <div className="flex gap-2">
                  <div className="relative flex-1">
                    <Mail className="absolute left-3 top-3 h-4 w-4 text-muted-foreground" />
                    <Input
                      type="email"
                      placeholder="colleague@example.com"
                      className="pl-9"
                      value={invitationEmail}
                      onChange={e => setInvitationEmail(e.target.value)}
                      disabled={isCompleting || isInviting}
                      onKeyPress={e => {
                        if (e.key === 'Enter' && invitationEmail.trim()) {
                          handleAddInvitation();
                        }
                      }}
                    />
                  </div>
                  <Button
                    type="button"
                    size="icon"
                    onClick={handleAddInvitation}
                    disabled={!invitationEmail.trim() || isCompleting || isInviting}
                  >
                    <UserPlus className="h-4 w-4" />
                    <span className="sr-only">Add</span>
                  </Button>
                </div>

                <div className="grid gap-2">
                  <Label>Role</Label>
                  <Select
                    value={invitationRole}
                    onValueChange={value =>
                      setInvitationRole(value as 'member' | 'admin' | 'owner')
                    }
                    disabled={isCompleting || isInviting}
                  >
                    <SelectTrigger>
                      <SelectValue placeholder="Select role" />
                    </SelectTrigger>
                    <SelectContent>
                      <SelectItem value="member">Member</SelectItem>
                      <SelectItem value="admin">Admin</SelectItem>
                      <SelectItem value="owner">Owner</SelectItem>
                    </SelectContent>
                  </Select>
                </div>

                {invitedMembers.length > 0 && (
                  <div className="border rounded-lg p-3">
                    <h4 className="text-sm font-medium mb-2">Invited Members</h4>
                    <div className="flex flex-wrap gap-2">
                      {invitedMembers.map(email => (
                        <div
                          key={email}
                          className="flex items-center gap-2 bg-muted px-3 py-1 rounded-full"
                        >
                          <span className="text-sm">{email}</span>
                          <button
                            type="button"
                            onClick={() => handleRemoveInvitation(email)}
                            className="text-muted-foreground hover:text-foreground"
                            disabled={isCompleting || isInviting}
                          >
                            <X className="h-3 w-3" />
                          </button>
                        </div>
                      ))}
                    </div>
                  </div>
                )}
              </div>

              <div className="flex flex-col gap-3">
                <Button
                  type="button"
                  className="w-full"
                  onClick={() => handleTeamStep(false)}
                  disabled={isCompleting || isInviting}
                >
                  {isInviting ? (
                    <>
                      <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                      Sending invitations...
                    </>
                  ) : (
                    'Complete setup'
                  )}
                </Button>
                <Button
                  type="button"
                  variant="outline"
                  className="w-full"
                  disabled={isCompleting || isInviting}
                  onClick={() => handleTeamStep(true)}
                >
                  Skip for now
                </Button>
              </div>
            </div>
          </CardContent>
        </Card>
        <div className="text-center">
          <Button
            variant="ghost"
            size="sm"
            onClick={() => {
              setStep('workspace');
              setInvitedMembers([]);
            }}
            disabled={isCompleting || isInviting}
            className="text-muted-foreground"
          >
            ← Back
          </Button>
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
                    'Continue'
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
