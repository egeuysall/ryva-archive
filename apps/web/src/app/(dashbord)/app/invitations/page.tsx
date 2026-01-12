'use client';

import React from 'react';
import { useRouter } from 'next/navigation';
import { formatDistanceToNow } from 'date-fns';
import { Clock, Check, X, Loader2, UserCircle2, Send, UserPlus, Mail } from 'lucide-react';
import { toast } from 'sonner';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import {
  useListUserInvitations,
  useAcceptInvitation,
  useDeclineInvitation,
  useListPendingInvitations,
  useCancelInvitation,
  useResendInvitation,
  useInviteMember,
} from '@/modules/organizations/hooks/use-organization-api';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import { Avatar, AvatarImage, AvatarFallback } from '@/components/ui/avatar';
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog';

export default function InvitationsPage() {
  const router = useRouter();
  const {
    data: userInvitationsData,
    isLoading: isUserInvitationsLoading,
    error: userInvitationsError,
  } = useListUserInvitations();
  const acceptInvitation = useAcceptInvitation();
  const declineInvitation = useDeclineInvitation();
  const cancelInvitation = useCancelInvitation();
  const resendInvitation = useResendInvitation();
  const inviteMember = useInviteMember();

  const [invitationToDecline, setInvitationToDecline] = React.useState<{
    id: string;
    orgName: string;
  } | null>(null);
  const [invitationToCancel, setInvitationToCancel] = React.useState<{
    id: string;
    email: string;
  } | null>(null);

  // Invitation form state
  const [invitationEmail, setInvitationEmail] = React.useState('');
  const [invitationRole, setInvitationRole] = React.useState<'member' | 'admin' | 'owner'>(
    'member'
  );
  const [invitedMembers, setInvitedMembers] = React.useState<string[]>([]);
  const [isInviting, setIsInviting] = React.useState(false);

  // Get active organization ID from localStorage
  const [activeOrgId, setActiveOrgId] = React.useState<string | null>(null);
  const {
    data: pendingInvitationsData,
    isLoading: isPendingInvitationsLoading,
    error: pendingInvitationsError,
  } = useListPendingInvitations(activeOrgId || '');

  React.useEffect(() => {
    const orgId = localStorage.getItem('ryva:active-org-id');
    setActiveOrgId(orgId);
  }, []);

  const handleAddInvitation = () => {
    if (invitationEmail.trim() && !invitedMembers.includes(invitationEmail.trim())) {
      setInvitedMembers([...invitedMembers, invitationEmail.trim()]);
      setInvitationEmail('');
    }
  };

  const handleRemoveInvitation = (email: string) => {
    setInvitedMembers(invitedMembers.filter(e => e !== email));
  };

  const handleSendInvitations = async () => {
    if (invitedMembers.length === 0 || !activeOrgId) return;

    setIsInviting(true);
    try {
      // Send invitations for all invited members
      for (const email of invitedMembers) {
        await inviteMember.mutateAsync({
          organizationId: activeOrgId,
          data: {
            email,
            role: invitationRole,
          },
        });
      }

      toast.success('Invitations sent!', {
        description: `${invitedMembers.length} invitation(s) sent successfully.`,
      });

      // Clear the form
      setInvitedMembers([]);
      setInvitationEmail('');
      setInvitationRole('member');

      // Refresh the pending invitations list
      setTimeout(() => {
        window.location.reload();
      }, 1000);
    } catch (error) {
      let message = 'Failed to send invitations';
      if (error && typeof error === 'object' && 'error' in error) {
        const apiError = error as { error?: { message?: string } };
        if (apiError.error?.message) {
          message = apiError.error.message;
        }
      }
      toast.error('Invitation failed', {
        description: message,
      });
    } finally {
      setIsInviting(false);
    }
  };

  const handleAccept = async (invitationId: string, orgName: string) => {
    acceptInvitation.mutate(invitationId, {
      onSuccess: () => {
        toast.success('Invitation accepted!', {
          description: `You have joined ${orgName}. Redirecting...`,
        });

        // Redirect to the organization
        setTimeout(() => {
          router.push('/app');
        }, 1500);
      },
      onError: (err: unknown) => {
        let message = 'Failed to accept invitation';
        if (err && typeof err === 'object' && 'error' in err) {
          const apiError = err as { error?: { message?: string } };
          if (apiError.error?.message) {
            message = apiError.error.message;
          }
        }
        toast.error('Accept failed', {
          description: message,
        });
      },
    });
  };

  const handleDecline = async (invitationId: string) => {
    declineInvitation.mutate(invitationId, {
      onSuccess: () => {
        toast.success('Invitation declined', {
          description: 'The invitation has been declined.',
        });
        setInvitationToDecline(null);
      },
      onError: (err: unknown) => {
        let message = 'Failed to decline invitation';
        if (err && typeof err === 'object' && 'error' in err) {
          const apiError = err as { error?: { message?: string } };
          if (apiError.error?.message) {
            message = apiError.error.message;
          }
        }
        toast.error('Decline failed', {
          description: message,
        });
      },
    });
  };

  const handleCancelInvitation = async (invitationId: string) => {
    cancelInvitation.mutate(
      {
        organizationId: activeOrgId || '',
        invitationId,
      },
      {
        onSuccess: () => {
          toast.success('Invitation canceled', {
            description: 'The invitation has been canceled successfully.',
          });
          setInvitationToCancel(null);
        },
        onError: (err: unknown) => {
          let message = 'Failed to cancel invitation';
          if (err && typeof err === 'object' && 'error' in err) {
            const apiError = err as { error?: { message?: string } };
            if (apiError.error?.message) {
              message = apiError.error.message;
            }
          }
          toast.error('Cancel failed', {
            description: message,
          });
        },
      }
    );
  };

  const handleResendInvitation = async (invitationId: string, email: string) => {
    resendInvitation.mutate(
      {
        organizationId: activeOrgId || '',
        invitationId,
      },
      {
        onSuccess: () => {
          toast.success('Invitation resent!', {
            description: `A new invitation has been sent to ${email}.`,
          });
        },
        onError: (err: unknown) => {
          let message = 'Failed to resend invitation';
          if (err && typeof err === 'object' && 'error' in err) {
            const apiError = err as { error?: { message?: string } };
            if (apiError.error?.message) {
              message = apiError.error.message;
            }
          }
          toast.error('Resend failed', {
            description: message,
          });
        },
      }
    );
  };

  if (isUserInvitationsLoading || isPendingInvitationsLoading) {
    return (
      <div className="container max-w-4xl mx-auto py-8">
        <div className="flex items-center justify-center py-12">
          <Loader2 className="h-8 w-8 animate-spin text-muted-foreground" />
        </div>
      </div>
    );
  }

  if (userInvitationsError || pendingInvitationsError) {
    return (
      <div className="container max-w-4xl mx-auto py-8">
        <Card>
          <CardContent className="pt-6">
            <div className="flex flex-col items-center justify-center py-8 text-center">
              <X className="h-12 w-12 text-destructive mb-2" />
              <p className="text-sm text-muted-foreground">Failed to load invitations</p>
            </div>
          </CardContent>
        </Card>
      </div>
    );
  }

  const userInvitations = userInvitationsData?.invitations || [];
  const pendingInvitations = pendingInvitationsData?.invitations || [];

  return (
    <div>
      <div className="container max-w-4xl mx-auto space-y-6">
        {/* Header */}
        <div>
          <h1 className="text-3xl font-bold tracking-tight flex items-center gap-2">Invitations</h1>
          <p className="text-muted-foreground mt-2">Manage your organization invitations</p>
        </div>

        {/* Received Invitations List */}
        <Card>
          <CardHeader>
            <CardTitle>Received Invitations</CardTitle>
            <CardDescription>
              {userInvitations.length === 0
                ? 'You have no pending invitations'
                : `You have ${userInvitations.length} pending ${userInvitations.length === 1 ? 'invitation' : 'invitations'}`}
            </CardDescription>
          </CardHeader>
          <CardContent>
            {userInvitations.length === 0 ? (
              <div className="flex flex-col items-center justify-center py-12 text-center">
                <p className="text-lg font-medium mb-1">No invitations</p>
                <p className="text-sm text-muted-foreground">
                  When you receive an invitation, it will appear here
                </p>
              </div>
            ) : (
              <div className="space-y-4">
                {userInvitations.map(invitation => {
                  const isAccepting =
                    acceptInvitation.isPending &&
                    acceptInvitation.variables === invitation.invitation_id;
                  const isDeclining =
                    declineInvitation.isPending &&
                    declineInvitation.variables === invitation.invitation_id;
                  const isProcessing = isAccepting || isDeclining;

                  return (
                    <div
                      key={invitation.invitation_id}
                      className="flex items-start justify-between p-6 border rounded-lg hover:bg-muted/50 transition-colors"
                    >
                      <div className="flex items-start gap-4 flex-1">
                        <div className="flex-1 min-w-0">
                          <div className="flex items-center gap-3 mb-2">
                            <div className="flex items-baseline gap-4 min-w-0 flex-1">
                              <Avatar className="h-8 w-8 shrink-0">
                                <AvatarImage
                                  src={invitation.invited_by_avatar || undefined}
                                  alt={invitation.invited_by_name || 'Inviter'}
                                />
                                <AvatarFallback>
                                  {invitation.invited_by_name ? (
                                    (() => {
                                      const names = invitation.invited_by_name.trim().split(/\s+/);
                                      if (names.length >= 2) {
                                        return `${names[0][0]}${names[names.length - 1][0]}`.toUpperCase();
                                      }
                                      return names[0][0].toUpperCase();
                                    })()
                                  ) : (
                                    <UserCircle2 className="h-5 w-5" />
                                  )}
                                </AvatarFallback>
                              </Avatar>
                              <h3 className="text-lg font-semibold truncate">
                                {invitation.organization_name}
                              </h3>
                              <Badge variant="secondary" className="shrink-0">
                                {invitation.role}
                              </Badge>
                            </div>
                          </div>
                          <div className="flex items-center gap-4 text-sm text-muted-foreground mb-2">
                            <span className="flex items-center gap-1">
                              <Clock className="h-3.5 w-3.5" />
                              {formatDistanceToNow(new Date(invitation.sent_at), {
                                addSuffix: true,
                              })}
                            </span>
                            {invitation.invited_by_name && (
                              <span> Invited by {invitation.invited_by_name}</span>
                            )}
                          </div>
                          <p className="text-xs text-muted-foreground">
                            Expires{' '}
                            {formatDistanceToNow(new Date(invitation.expires_at), {
                              addSuffix: true,
                            })}
                          </p>
                        </div>
                      </div>

                      <div className="flex items-center gap-2 ml-6">
                        <Button
                          size="default"
                          onClick={() =>
                            handleAccept(invitation.invitation_id, invitation.organization_name)
                          }
                          disabled={isProcessing}
                        >
                          {isAccepting ? (
                            <Loader2 className="h-4 w-4 animate-spin mr-2" />
                          ) : (
                            <Check className="h-4 w-4 mr-2" />
                          )}
                          Accept
                        </Button>
                        <Button
                          size="default"
                          variant="outline"
                          onClick={() =>
                            setInvitationToDecline({
                              id: invitation.invitation_id,
                              orgName: invitation.organization_name,
                            })
                          }
                          disabled={isProcessing}
                        >
                          {isDeclining ? (
                            <Loader2 className="h-4 w-4 animate-spin mr-2" />
                          ) : (
                            <X className="h-4 w-4 mr-2" />
                          )}
                          Decline
                        </Button>
                      </div>
                    </div>
                  );
                })}
              </div>
            )}
          </CardContent>
        </Card>

        {/* Invite New Members Section */}
        {activeOrgId && (
          <Card>
            <CardHeader>
              <CardTitle>Invite New Members</CardTitle>
              <CardDescription>Invite team members to join your organization</CardDescription>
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
                        disabled={isInviting}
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
                      disabled={!invitationEmail.trim() || isInviting}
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
                      disabled={isInviting}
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
                              disabled={isInviting}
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
                    onClick={handleSendInvitations}
                    disabled={isInviting || invitedMembers.length === 0}
                  >
                    {isInviting ? (
                      <>
                        <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                        Sending invitations...
                      </>
                    ) : (
                      <>
                        <Send className="mr-2 h-4 w-4" />
                        Send {invitedMembers.length}{' '}
                        {invitedMembers.length === 1 ? 'invitation' : 'invitations'}
                      </>
                    )}
                  </Button>
                </div>
              </div>
            </CardContent>
          </Card>
        )}

        {/* Sent Invitations Section */}
        {activeOrgId && (
          <Card>
            <CardHeader>
              <CardTitle>Sent Invitations</CardTitle>
              <CardDescription>
                {pendingInvitations.length === 0
                  ? 'No pending invitations sent by you'
                  : `You have sent ${pendingInvitations.length} pending ${pendingInvitations.length === 1 ? 'invitation' : 'invitations'}`}
              </CardDescription>
            </CardHeader>
            <CardContent>
              {pendingInvitations.length === 0 ? (
                <div className="flex flex-col items-center justify-center py-12 text-center">
                  <p className="text-lg font-medium mb-1">No sent invitations</p>
                  <p className="text-sm text-muted-foreground">
                    Invite team members to see them here
                  </p>
                </div>
              ) : (
                <div className="space-y-4">
                  {pendingInvitations.map(invitation => {
                    const isCanceling =
                      cancelInvitation.isPending &&
                      cancelInvitation.variables?.invitationId === invitation.invitation_id;
                    const isResending =
                      resendInvitation.isPending &&
                      resendInvitation.variables?.invitationId === invitation.invitation_id;
                    const isProcessing = isCanceling || isResending;

                    return (
                      <div
                        key={invitation.invitation_id}
                        className="flex items-start justify-between p-6 border rounded-lg hover:bg-muted/50 transition-colors"
                      >
                        <div className="flex items-start gap-4 flex-1">
                          <div className="flex-1 min-w-0">
                            <div className="flex items-center gap-3 mb-2">
                              <div className="flex items-baseline gap-4 min-w-0 flex-1">
                                <Avatar className="h-8 w-8 shrink-0">
                                  <AvatarImage
                                    src={invitation.invited_by_avatar || undefined}
                                    alt={invitation.invited_by_name || 'Invitee'}
                                  />
                                  <AvatarFallback>
                                    {invitation.invited_by_name ? (
                                      (() => {
                                        const names = invitation.invited_by_name
                                          .trim()
                                          .split(/\s+/);
                                        if (names.length >= 2) {
                                          return `${names[0][0]}${names[names.length - 1][0]}`.toUpperCase();
                                        }
                                        return names[0][0].toUpperCase();
                                      })()
                                    ) : (
                                      <UserCircle2 className="h-5 w-5" />
                                    )}
                                  </AvatarFallback>
                                </Avatar>
                                <p className="font-medium truncate">{invitation.email}</p>
                                <Badge variant="secondary" className="shrink-0">
                                  {invitation.role}
                                </Badge>
                              </div>
                            </div>
                            <div className="flex items-center gap-4 text-sm text-muted-foreground mb-2">
                              <span className="flex items-center gap-1">
                                <Clock className="h-3.5 w-3.5" />
                                Sent{' '}
                                {formatDistanceToNow(new Date(invitation.sent_at), {
                                  addSuffix: true,
                                })}
                              </span>
                              {invitation.invited_by_name && (
                                <span>by {invitation.invited_by_name}</span>
                              )}
                            </div>
                            <p className="text-xs text-muted-foreground">
                              Expires{' '}
                              {formatDistanceToNow(new Date(invitation.expires_at), {
                                addSuffix: true,
                              })}
                            </p>
                          </div>
                        </div>
                        <div className="flex items-center gap-2 ml-6">
                          <Button
                            size="default"
                            variant="ghost"
                            onClick={() =>
                              handleResendInvitation(invitation.invitation_id, invitation.email)
                            }
                            disabled={isProcessing}
                          >
                            {isResending ? (
                              <Loader2 className="h-4 w-4 animate-spin mr-2" />
                            ) : (
                              <>
                                <Send className="h-4 w-4 mr-2" />
                                Resend
                              </>
                            )}
                          </Button>
                          <Button
                            size="default"
                            variant="ghost"
                            onClick={() =>
                              setInvitationToCancel({
                                id: invitation.invitation_id,
                                email: invitation.email,
                              })
                            }
                            disabled={isProcessing}
                          >
                            {isCanceling ? (
                              <Loader2 className="h-4 w-4 animate-spin mr-2" />
                            ) : (
                              <>
                                <X className="h-4 w-4 mr-2" />
                                Cancel
                              </>
                            )}
                          </Button>
                        </div>
                      </div>
                    );
                  })}
                </div>
              )}
            </CardContent>
          </Card>
        )}
      </div>

      {/* Decline Confirmation Dialog */}
      <AlertDialog
        open={invitationToDecline !== null}
        onOpenChange={open => !open && setInvitationToDecline(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Decline Invitation?</AlertDialogTitle>
            <AlertDialogDescription>
              Are you sure you want to decline the invitation to join{' '}
              <span className="font-semibold text-foreground">{invitationToDecline?.orgName}</span>?
              You can&apos;t undo this action, but you can be invited again.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => {
                if (invitationToDecline) {
                  handleDecline(invitationToDecline.id);
                }
              }}
              className="bg-destructive hover:bg-destructive/90"
            >
              Decline Invitation
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>

      {/* Cancel Confirmation Dialog */}
      <AlertDialog
        open={invitationToCancel !== null}
        onOpenChange={open => !open && setInvitationToCancel(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Cancel Invitation?</AlertDialogTitle>
            <AlertDialogDescription>
              This will permanently cancel the invitation. The recipient will no longer be able to
              join your organization using this invitation link.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Keep Invitation</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => {
                if (invitationToCancel) {
                  handleCancelInvitation(invitationToCancel.id);
                }
              }}
              className="bg-destructive hover:bg-destructive/90"
            >
              Cancel Invitation
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  );
}
