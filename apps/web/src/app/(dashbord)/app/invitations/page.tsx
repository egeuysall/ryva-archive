'use client';

import React from 'react';
import { useRouter } from 'next/navigation';
import { formatDistanceToNow } from 'date-fns';
import { Clock, Check, X, Loader2, UserCircle2 } from 'lucide-react';
import { toast } from 'sonner';
import {
  useListUserInvitations,
  useAcceptInvitation,
  useDeclineInvitation,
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
  const { data, isLoading, error } = useListUserInvitations();
  const acceptInvitation = useAcceptInvitation();
  const declineInvitation = useDeclineInvitation();

  const [invitationToDecline, setInvitationToDecline] = React.useState<{
    id: string;
    orgName: string;
  } | null>(null);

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

  if (isLoading) {
    return (
      <div className="container max-w-4xl mx-auto py-8">
        <div className="flex items-center justify-center py-12">
          <Loader2 className="h-8 w-8 animate-spin text-muted-foreground" />
        </div>
      </div>
    );
  }

  if (error) {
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

  const invitations = data?.invitations || [];

  return (
    <div>
      <div className="container max-w-4xl mx-auto space-y-6">
        {/* Header */}
        <div>
          <h1 className="text-3xl font-bold tracking-tight flex items-center gap-2">Invitations</h1>
          <p className="text-muted-foreground mt-2">Accept invitations to join organizations</p>
        </div>

        {/* Invitations List */}
        <Card>
          <CardHeader>
            <CardTitle>Pending Invitations</CardTitle>
            <CardDescription>
              {invitations.length === 0
                ? 'You have no pending invitations'
                : `You have ${invitations.length} pending ${invitations.length === 1 ? 'invitation' : 'invitations'}`}
            </CardDescription>
          </CardHeader>
          <CardContent>
            {invitations.length === 0 ? (
              <div className="flex flex-col items-center justify-center py-12 text-center">
                <p className="text-lg font-medium mb-1">No invitations</p>
                <p className="text-sm text-muted-foreground">
                  When you receive an invitation, it will appear here
                </p>
              </div>
            ) : (
              <div className="space-y-4">
                {invitations.map(invitation => {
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
    </div>
  );
}
