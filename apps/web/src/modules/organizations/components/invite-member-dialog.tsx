'use client';

import React from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Loader2, Mail, UserPlus } from 'lucide-react';
import { toast } from 'sonner';
import { useInviteMember } from '../hooks/use-organization-api';
import { inviteMemberSchema, type InviteMemberRequest } from '@/lib/api/types';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Input } from '@/components/ui/input';
import { Button } from '@/components/ui/button';

interface InviteMemberDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  organizationId: string;
  organizationName?: string;
  onSuccess?: () => void;
}

export function InviteMemberDialog({
  open,
  onOpenChange,
  organizationId,
  organizationName,
  onSuccess,
}: InviteMemberDialogProps) {
  const inviteMember = useInviteMember();

  const form = useForm<InviteMemberRequest>({
    resolver: zodResolver(inviteMemberSchema),
    defaultValues: {
      email: '',
      role: 'member',
    },
  });

  const onSubmit = (data: InviteMemberRequest) => {
    inviteMember.mutate(
      {
        organizationId,
        data,
      },
      {
        onSuccess: () => {
          toast.success('Invitation sent!', {
            description: `An invitation has been sent to ${data.email}. They will receive an email to join ${organizationName || 'your organization'}.`,
          });

          form.reset();
          onOpenChange(false);
          onSuccess?.();
        },
        onError: (error: unknown) => {
          // Extract error message from API response
          let message = 'Failed to send invitation';
          let title = 'Invitation failed';

          if (error && typeof error === 'object' && 'error' in error) {
            const apiError = error as {
              error?: { message?: string; details?: Record<string, string> };
            };
            if (apiError.error?.message) {
              message = apiError.error.message;

              // Customize title for specific errors
              if (message.toLowerCase().includes('already sent')) {
                title = 'Invitation already exists';
              } else if (message.toLowerCase().includes('permission')) {
                title = 'Permission denied';
              }
            }
          } else if (error instanceof Error) {
            message = error.message;
          }

          toast.error(title, {
            description: message,
          });
        },
      }
    );
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-[500px]">
        <DialogHeader>
          <DialogTitle className="flex items-center gap-2">
            <UserPlus className="h-5 w-5" />
            Invite Team Member
          </DialogTitle>
          <DialogDescription>
            Send an invitation to join{' '}
            {organizationName ? (
              <span className="font-medium text-foreground">{organizationName}</span>
            ) : (
              'your organization'
            )}
            . They&apos;ll receive an email with instructions.
          </DialogDescription>
        </DialogHeader>

        <Form {...form}>
          <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-6">
            <FormField
              control={form.control}
              name="email"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Email Address</FormLabel>
                  <FormControl>
                    <div className="relative">
                      <Mail className="absolute left-3 top-3 h-4 w-4 text-muted-foreground" />
                      <Input
                        placeholder="colleague@example.com"
                        type="email"
                        className="pl-9"
                        {...field}
                        disabled={inviteMember.isPending}
                        autoFocus
                      />
                    </div>
                  </FormControl>
                  <FormDescription>
                    Enter the email address of the person you want to invite.
                  </FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="role"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Role</FormLabel>
                  <Select
                    onValueChange={field.onChange}
                    defaultValue={field.value}
                    disabled={inviteMember.isPending}
                  >
                    <FormControl>
                      <SelectTrigger>
                        <SelectValue placeholder="Select a role" />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent>
                      <SelectItem value="member">
                        <div className="flex flex-col">
                          <span className="font-medium">Member</span>
                          <span className="text-xs text-muted-foreground">
                            Can view and collaborate on projects
                          </span>
                        </div>
                      </SelectItem>
                      <SelectItem value="admin">
                        <div className="flex flex-col">
                          <span className="font-medium">Admin</span>
                          <span className="text-xs text-muted-foreground">
                            Can manage members and settings
                          </span>
                        </div>
                      </SelectItem>
                      <SelectItem value="owner">
                        <div className="flex flex-col">
                          <span className="font-medium">Owner</span>
                          <span className="text-xs text-muted-foreground">
                            Full access to everything
                          </span>
                        </div>
                      </SelectItem>
                    </SelectContent>
                  </Select>
                  <FormDescription>
                    Choose the level of access for this team member.
                  </FormDescription>
                  <FormMessage />
                </FormItem>
              )}
            />

            <DialogFooter>
              <Button
                type="button"
                variant="outline"
                onClick={() => onOpenChange(false)}
                disabled={inviteMember.isPending}
              >
                Cancel
              </Button>
              <Button type="submit" disabled={inviteMember.isPending}>
                {inviteMember.isPending && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                Send Invitation
              </Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  );
}
