'use client';

import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import * as z from 'zod';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Spinner } from '@/components/ui/spinner';
import { Card, CardContent } from '@/components/ui/card';
import {
  Form,
  FormControl,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form';
import { toast } from 'sonner';
import { useEffect } from 'react';

const waitlistSchema = z.object({
  email: z.email('Please enter a valid email address'),
  name: z.string().min(1, 'Please enter your name'),
});

type WaitlistFormValues = z.infer<typeof waitlistSchema>;

interface WaitlistFormProps {
  onSubmit: (data: WaitlistFormValues) => void;
  isPending: boolean;
  error: Error | null;
}

export function WaitlistForm({ onSubmit, isPending, error }: WaitlistFormProps) {
  const form = useForm<WaitlistFormValues>({
    resolver: zodResolver(waitlistSchema),
    defaultValues: {
      email: '',
      name: '',
    },
  });

  // Show error toast when error changes
  useEffect(() => {
    if (error) {
      toast.error('Failed to join waitlist', {
        description: error.message,
      });
    }
  }, [error]);

  return (
    <Card>
      <CardContent className="pt-6">
        <Form {...form}>
          <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-4">
            <FormField
              control={form.control}
              name="name"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Name</FormLabel>
                  <FormControl>
                    <Input
                      type="text"
                      placeholder="John Doe"
                      disabled={isPending}
                      autoFocus
                      {...field}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <FormField
              control={form.control}
              name="email"
              render={({ field }) => (
                <FormItem>
                  <FormLabel>Email</FormLabel>
                  <FormControl>
                    <Input
                      type="email"
                      placeholder="john@example.com"
                      disabled={isPending}
                      {...field}
                    />
                  </FormControl>
                  <FormMessage />
                </FormItem>
              )}
            />

            <Button
              type="submit"
              disabled={isPending || !form.formState.isValid}
              className="w-full"
              size="lg"
            >
              {isPending ? (
                <>
                  <Spinner className="mr-2" /> Securing your spot...
                </>
              ) : (
                'Get Early Access'
              )}
            </Button>
          </form>
        </Form>
      </CardContent>
    </Card>
  );
}
