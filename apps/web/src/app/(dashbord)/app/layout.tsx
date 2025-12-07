import Link from 'next/link';
import { redirect } from 'next/navigation';
import { createClient } from '@/lib/supabase/server';
import { siteConfig } from '@/lib/config';

async function checkOnboardingStatus(): Promise<boolean> {
  try {
    const supabase = await createClient();
    const {
      data: { session },
    } = await supabase.auth.getSession();

    if (!session) return false;

    const response = await fetch(`${siteConfig.apiUrl}/v1/auth/me`, {
      headers: {
        Authorization: `Bearer ${session.access_token}`,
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

export default async function AppLayout({ children }: { children: React.ReactNode }) {
  const supabase = await createClient();
  const {
    data: { user },
  } = await supabase.auth.getUser();

  // Redirect to login if not authenticated
  if (!user) {
    redirect('/login');
  }

  // Check if onboarding is completed
  const onboardingCompleted = await checkOnboardingStatus();

  // Redirect to onboarding if not completed
  if (!onboardingCompleted) {
    redirect('/onboarding');
  }

  return (
    <div className="min-h-screen">
      <header className="border-b">
        <div className="container flex items-center justify-between py-4">
          <Link href="/app">
            <h1 className="text-xl font-semibold">Ryva</h1>
          </Link>
          <nav className="flex items-center gap-6">
            <Link
              href="/app"
              className="text-sm text-muted-foreground hover:text-foreground transition-colors"
            >
              App
            </Link>
            <Link
              href="/app/settings"
              className="text-sm text-muted-foreground hover:text-foreground transition-colors"
            >
              Settings
            </Link>
            <p className="text-sm text-muted-foreground">{user.email}</p>
          </nav>
        </div>
      </header>
      <main className="container py-8">{children}</main>
    </div>
  );
}
