import { GalleryVerticalEnd } from 'lucide-react';
import Link from 'next/link';
import type { Metadata } from 'next';

import { SignupForm } from '@/modules/auth/components';

export const metadata: Metadata = {
  title: 'Sign Up',
  description: 'Create your Ryva account and start building faster',
};

export default function SignupPage() {
  return (
    <div className="bg-muted flex min-h-svh flex-col items-center justify-center gap-6 p-6 md:p-10">
      <div className="flex w-full max-w-sm flex-col gap-6">
        <Link
          href="/"
          className="flex items-center gap-2 self-center font-medium no-underline text-primary-foreground"
        >
          <div className="bg-background text-primary-foreground flex size-6 items-center justify-center rounded-md">
            <GalleryVerticalEnd className="size-4" />
          </div>
          Ryva
        </Link>
        <SignupForm />
      </div>
    </div>
  );
}
