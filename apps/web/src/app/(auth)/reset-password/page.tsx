import { GalleryVerticalEnd } from 'lucide-react';
import Link from 'next/link';

import { ResetPasswordForm } from '@/modules/auth/components';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import type { Metadata } from 'next';

export const metadata: Metadata = {
  title: 'Reset Password',
  description: 'Reset your Ryva account password',
};

interface ResetPasswordPageProps {
  searchParams: Promise<{
    error?: string;
    error_code?: string;
    error_description?: string;
  }>;
}

export default async function ResetPasswordPage({ searchParams }: ResetPasswordPageProps) {
  const params = await searchParams;
  const hasError = params.error === 'access_denied';
  const isExpired = params.error_code === 'otp_expired';

  return (
    <div className="flex min-h-svh flex-col items-center justify-center gap-6 bg-muted p-6 md:p-10">
      <div className="flex w-full max-w-sm flex-col gap-6">
        <Link
          href="/"
          className="flex items-center gap-2 self-center font-medium no-underline text-primary-foreground"
        >
          <div className="flex h-6 w-6 items-center justify-center rounded-md bg-background text-primary-foreground">
            <GalleryVerticalEnd className="size-4" />
          </div>
          Ryva
        </Link>

        {hasError && isExpired ? (
          <Card>
            <CardHeader className="text-center">
              <CardTitle className="text-xl">Reset link expired</CardTitle>
              <CardDescription>
                This password reset link has expired or has already been used. Please request a new
                one.
              </CardDescription>
            </CardHeader>
            <CardContent className="space-y-4">
              <Button asChild className="w-full">
                <Link href="/forgot-password">Request new reset link</Link>
              </Button>
              <Button asChild variant="outline" className="w-full">
                <Link href="/login">Back to login</Link>
              </Button>
            </CardContent>
          </Card>
        ) : (
          <ResetPasswordForm />
        )}
      </div>
    </div>
  );
}
