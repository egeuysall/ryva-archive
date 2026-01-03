'use client';

import React from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { Loader2 } from 'lucide-react';
import { toast } from 'sonner';
import { useCreateOrganization } from '../hooks/use-organization-api';
import { createOrganizationSchema, type CreateOrganizationRequest } from '@/lib/api/types';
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
import { Input } from '@/components/ui/input';
import { Button } from '@/components/ui/button';

interface CreateOrganizationDialogProps {
  open: boolean;
  onOpenChange: (open: boolean) => void;
  onSuccess?: (organizationId: string) => void;
}

export function CreateOrganizationDialog({
  open,
  onOpenChange,
  onSuccess,
}: CreateOrganizationDialogProps) {
  const createOrganization = useCreateOrganization();

  const form = useForm({
    resolver: zodResolver(createOrganizationSchema),
    defaultValues: {
      name: '',
      plan: 'free' as const, // Free plan only - Stripe will handle upgrades later
    },
  });

  const onSubmit = (data: CreateOrganizationRequest) => {
    const payload: CreateOrganizationRequest = {
      name: data.name,
      plan: 'free', // Free plan only until Stripe integration
    };

    createOrganization.mutate(payload, {
      onSuccess: result => {
        toast.success('Organization created successfully!', {
          description: `${data.name} has been created.`,
        });

        form.reset();
        onOpenChange(false);
        if (result?.id) {
          onSuccess?.(result.id);
        }
      },
      onError: (error: unknown) => {
        // Extract error message from API response
        let message = 'Failed to create organization';
        let title = 'Creation failed';

        if (error && typeof error === 'object' && 'error' in error) {
          const apiError = error as {
            error?: { message?: string; details?: Record<string, string> };
          };
          if (apiError.error?.message) {
            message = apiError.error.message;
            // If it's a plan limit error, customize the title
            if (
              message.toLowerCase().includes('free plan') ||
              message.toLowerCase().includes('only create one')
            ) {
              title = 'Organization limit reached';
            }
          }
        } else if (error instanceof Error) {
          message = error.message;
        }

        toast.error(title, {
          description: message,
        });
      },
    });
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="sm:max-w-[500px]">
        <DialogHeader>
          <DialogTitle>Create Your Workspace</DialogTitle>
          <DialogDescription>
            Give your workspace a name. You can invite team members and upgrade later.
          </DialogDescription>
        </DialogHeader>

        <Form {...form}>
          <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-6">
            <FormField
              control={form.control}
              name="name"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Workspace Name</FormLabel>
                  <FormControl>
                    <Input
                      placeholder="Acme Inc."
                      {...field}
                      disabled={createOrganization.isPending}
                      autoFocus
                    />
                  </FormControl>
                  <FormDescription>
                    This could be your company name, team name, or project name.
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
                disabled={createOrganization.isPending}
              >
                Cancel
              </Button>
              <Button type="submit" disabled={createOrganization.isPending}>
                {createOrganization.isPending && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
                Create Organization
              </Button>
            </DialogFooter>
          </form>
        </Form>
      </DialogContent>
    </Dialog>
  );
}
