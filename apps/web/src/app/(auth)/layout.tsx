'use client';

import { useEffect } from 'react';
import { useRouter, usePathname } from 'next/navigation';
import { useUser } from '@/modules/auth/hooks/use-auth-api';

export default function AuthLayout({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const pathname = usePathname();
  const { data: user, isLoading } = useUser();

  useEffect(() => {
    // Only redirect from login/signup if user is authenticated
    // Allow onboarding page for users who haven't completed it yet
    if (!isLoading && user) {
      const isAuthPage = pathname === '/login' || pathname === '/signup';
      if (isAuthPage) {
        router.replace('/app');
      }
    }
  }, [user, isLoading, router, pathname]);

  // Show nothing while checking auth only on login/signup pages
  const isAuthPage = pathname === '/login' || pathname === '/signup';
  if (isAuthPage && (isLoading || user)) {
    return null;
  }

  // Show auth pages
  return <>{children}</>;
}
