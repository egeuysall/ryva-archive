import { redirect } from 'next/navigation';
import { createClient } from '@/lib/supabase/server';
import { OnboardingFlow } from '@/modules/auth/components';
import { OptimizedImage } from '@/components/ui/optimized-image';
import { LightRays } from '@/components/ui/light-rays';
import { GridPattern } from '@/components/ui/grid-pattern';
import { siteConfig } from '@/lib/config';
import Link from 'next/link';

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
    <div className="relative min-h-screen w-full overflow-hidden flex flex-col">
      {/* Animated light rays background */}
      <LightRays
        count={8}
        color="oklch(0.2686 0 0 / 0.6)"
        blur={32}
        speed={4}
        length="80vh"
        className="-z-20"
      />

      {/* Static grid pattern background */}
      <GridPattern
        width={40}
        height={40}
        className="absolute inset-0 -z-10 stroke-muted fill-muted mask-[radial-gradient(350px_circle_at_center,white,transparent)] md:mask-[radial-gradient(450px_circle_at_center,white,transparent)] lg:mask-[radial-gradient(550px_circle_at_center,white,transparent)]"
      />

      <div className="relative w-full mx-auto max-w-md px-4 py-12 sm:py-16 md:py-20 flex-1 flex items-center">
        <main className="space-y-8 w-full">
          <div className="flex justify-center mb-6">
            <OptimizedImage
              src="/images/brand/logo.svg"
              alt="Ryva logo"
              width={48}
              height={48}
              className="h-10 w-10"
              priority
            />
          </div>

          <OnboardingFlow initialName={fullName} userEmail={email} />
        </main>
      </div>

      <footer className="pb-6 space-y-2">
        <div className="flex items-center justify-center gap-4 text-center text-sm text-muted-foreground">
          <Link href="/privacy" className="text-primary hover:text-primary/80 transition-colors">
            Privacy
          </Link>
          <span>&middot;</span>
          <Link href="/terms" className="text-primary hover:text-primary/80 transition-colors">
            Terms
          </Link>
        </div>
        <p className="text-center text-sm text-muted-foreground">
          &copy; {new Date().getFullYear()} Ryva. All rights reserved.
        </p>
      </footer>
    </div>
  );
}
