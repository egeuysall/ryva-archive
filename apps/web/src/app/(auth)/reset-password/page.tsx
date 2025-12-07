import { GalleryVerticalEnd } from 'lucide-react';
import Link from 'next/link';

import { ResetPasswordForm } from '@/components/reset-password-form';
import type { Metadata } from 'next';

export const metadata: Metadata = {
  title: 'Reset Password',
  description: 'Reset your Ryva account password',
};

export default function ResetPasswordPage() {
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
        <ResetPasswordForm />
      </div>
    </div>
  );
}
