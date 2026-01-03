'use client';

import React from 'react';
import { formatDistanceToNow } from 'date-fns';
import { Mail, Clock, Send, X, Loader2, UserX } from 'lucide-react';
import { toast } from 'sonner';
import {
  useListPendingInvitations,
  useCancelInvitation,
  useResendInvitation,
} from '../hooks/use-organization-api';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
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

interface PendingInvitationsProps {
  organizationId: string;
  organizationName?: string;
}

export function PendingInvitations({ organizationId, organizationName }: PendingInvitationsProps) {
  const { data, isLoading, error } = useListPendingInvitations(organizationId);
  const cancelInvitation = useCancelInvitation();
  const resendInvitation = useResendInvitation();

  const [invitationToCancel, setInvitationToCancel] = React.useState<string | null>(null);

  const handleCancelInvitation = async (invitationId: string) => {
    cancelInvitation.mutate(
      {
        organizationId,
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
        organizationId,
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

  if (isLoading) {
    return (
      <Card>
        <CardHeader>
          <CardTitle>Pending Invitations</CardTitle>
          <CardDescription>Team members who haven&apos;t accepted yet</CardDescription>
        </CardHeader>
        <CardContent>
          <div className="flex items-center justify-center py-8">
            <Loader2 className="h-6 w-6 animate-spin text-muted-foreground" />
          </div>
        </CardContent>
      </Card>
    );
  }

  if (error) {
    return (
      <Card>
        <CardHeader>
          <CardTitle>Pending Invitations</CardTitle>
          <CardDescription>Team members who haven&apos;t accepted yet</CardDescription>
        </CardHeader>
        <CardContent>
          <div className="flex flex-col items-center justify-center py-8 text-center">
            <UserX className="h-12 w-12 text-muted-foreground mb-2" />
            <p className="text-sm text-muted-foreground">Failed to load invitations</p>
          </div>
        </CardContent>
      </Card>
    );
  }

  const invitations = data?.invitations || [];

  return (
    <>
      <Card>
        <CardHeader>
          <CardTitle>Pending Invitations</CardTitle>
          <CardDescription>
            Team members who haven&apos;t accepted their invitation yet
          </CardDescription>
        </CardHeader>
        <CardContent>
          {invitations.length === 0 ? (
            <div className="flex flex-col items-center justify-center py-8 text-center">
              <p className="text-sm text-muted-foreground">No pending invitations</p>
              <p className="text-xs text-muted-foreground mt-1">
                Invite team members to get started
              </p>
            </div>
          ) : (
            <div className="space-y-4">
              {invitations.map(invitation => {
                const isPending =
                  cancelInvitation.isPending &&
                  cancelInvitation.variables?.invitationId === invitation.invitation_id;
                const isResending =
                  resendInvitation.isPending &&
                  resendInvitation.variables?.invitationId === invitation.invitation_id;

                return (
                  <div
                    key={invitation.invitation_id}
                    className="flex items-center justify-between p-4 border rounded-lg hover:bg-muted/50 transition-colors"
                  >
                    <div className="flex items-start gap-3 flex-1">
                      <div className="p-2 bg-primary/10 rounded-lg">
                        <Mail className="h-4 w-4 text-primary" />
                      </div>
                      <div className="flex-1 min-w-0">
                        <div className="flex items-center gap-2 mb-1">
                          <p className="font-medium truncate">{invitation.email}</p>
                          <Badge variant="secondary" className="shrink-0">
                            {invitation.role}
                          </Badge>
                        </div>
                        <div className="flex items-center gap-4 text-xs text-muted-foreground">
                          <span className="flex items-center gap-1">
                            <Clock className="h-3 w-3" />
                            Sent{' '}
                            {formatDistanceToNow(new Date(invitation.sent_at), { addSuffix: true })}
                          </span>
                          {invitation.invited_by_name && (
                            <span>by {invitation.invited_by_name}</span>
                          )}
                        </div>
                        <p className="text-xs text-muted-foreground mt-1">
                          Expires{' '}
                          {formatDistanceToNow(new Date(invitation.expires_at), {
                            addSuffix: true,
                          })}
                        </p>
                      </div>
                    </div>

                    <div className="flex items-center gap-2 ml-4">
                      <Button
                        size="sm"
                        variant="ghost"
                        onClick={() =>
                          handleResendInvitation(invitation.invitation_id, invitation.email)
                        }
                        disabled={isPending || isResending}
                      >
                        {isResending ? (
                          <Loader2 className="h-4 w-4 animate-spin" />
                        ) : (
                          <>
                            <Send className="h-4 w-4 mr-1" />
                            Resend
                          </>
                        )}
                      </Button>
                      <Button
                        size="sm"
                        variant="ghost"
                        onClick={() => setInvitationToCancel(invitation.invitation_id)}
                        disabled={isPending || isResending}
                      >
                        {isPending ? (
                          <Loader2 className="h-4 w-4 animate-spin" />
                        ) : (
                          <>
                            <X className="h-4 w-4 mr-1" />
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

      <AlertDialog
        open={invitationToCancel !== null}
        onOpenChange={open => !open && setInvitationToCancel(null)}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Cancel Invitation?</AlertDialogTitle>
            <AlertDialogDescription>
              This will permanently cancel the invitation. The recipient will no longer be able to
              join {organizationName || 'the organization'} using this invitation link.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Keep Invitation</AlertDialogCancel>
            <AlertDialogAction
              onClick={() => {
                if (invitationToCancel) {
                  handleCancelInvitation(invitationToCancel);
                }
              }}
              className="bg-destructive hover:bg-destructive/90"
            >
              Cancel Invitation
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
