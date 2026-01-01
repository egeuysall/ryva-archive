import { redirect } from 'next/navigation';
import { createClient } from '@/lib/supabase/server';
import { OnboardingFlow } from '@/modules/auth/components';
import { siteConfig } from '@/lib/config';
import { GalleryVerticalEnd } from 'lucide-react';
import Link from 'next/link';
import type { Metadata } from 'next';

export const metadata: Metadata = {
  title: 'Welcome to Ryva',
  description: 'Complete your profile setup and get started with Ryva',
};

async function checkOnboardingStatus(accessToken: string): Promise<boolean> {
  try {
    const response = await fetch(`${siteConfig.apiUrl}/v1/auth/me`, {
      headers: {
        Authorization: `Bearer ${accessToken}`,
      },
      cache: 'no-store',
    });

    if (!response.ok) return false;

    const data = await response.json();
    return data.data?.onboarding_completed ?? false;
  } catch {
    return false;
  }
}

export default async function OnboardingPage() {
  const supabase = await createClient();
  const {
    data: { user },
  } = await supabase.auth.getUser();

  // Redirect to login if not authenticated
  if (!user) {
    redirect('/login');
  }

  // Check if onboarding is already completed
  const {
    data: { session },
  } = await supabase.auth.getSession();

  if (session) {
    const onboardingCompleted = await checkOnboardingStatus(session.access_token);
    if (onboardingCompleted) {
      redirect('/app');
    }
  }

  // Get user metadata
  const fullName = user.user_metadata?.full_name;
  const email = user.email;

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
        <OnboardingFlow initialName={fullName} userEmail={email} />
      </div>
    </div>
  );
}
