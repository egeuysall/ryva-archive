'use client';

import { useEffect } from 'react';
import { useRouter, usePathname } from 'next/navigation';
import { useUser } from '@/modules/auth/hooks/use-auth-api';

export default function AuthLayout({ children }: { children: React.ReactNode }) {
  const router = useRouter();
  const pathname = usePathname();

  // Don't check user session on reset-password page (uses temporary token from email)
  const shouldCheckAuth = pathname !== '/reset-password' && pathname !== '/forgot-password';
  const { data: user, isLoading } = useUser({
    enabled: shouldCheckAuth,
  });

  useEffect(() => {
    // Simple and robust auth redirect logic
    if (!isLoading && user) {
      const isAuthPage = pathname === '/login' || pathname === '/signup';

      if (isAuthPage) {
        // Check for redirect loops by examining URL parameters
        try {
          const searchParams = new URLSearchParams(window.location.search);
          const redirectFrom = searchParams.get('redirect');

          // If we're being redirected from /app, we have a loop
          // Let the server-side middleware handle this case
          if (redirectFrom && redirectFrom.includes('/app')) {
            console.warn(
              'Redirect loop detected. Server-side middleware will handle authentication.'
            );

            // Clear the redirect parameter to break potential loops
            if (typeof window !== 'undefined') {
              const cleanUrl = new URL(window.location.href);
              cleanUrl.searchParams.delete('redirect');
              window.history.replaceState({}, '', cleanUrl);
            }

            return; // Don't redirect
          }

          // Safety: limit redirect attempts to prevent infinite loops
          const redirectAttempts = sessionStorage.getItem('authRedirectAttempts') || '0';
          const attempts = parseInt(redirectAttempts);

          if (attempts < 3) {
            sessionStorage.setItem('authRedirectAttempts', (attempts + 1).toString());
            console.log(`Redirecting from ${pathname} to /app (attempt ${attempts + 1})`);
            router.replace('/app');
          } else {
            console.warn('Maximum redirect attempts reached. Stopping to prevent infinite loop.');
            sessionStorage.removeItem('authRedirectAttempts');
          }
        } catch (error) {
          console.error('Error in auth redirect logic:', error);
          // If anything goes wrong, don't redirect to be safe
        }
      }
    }
  }, [user, isLoading, router, pathname]);

  // Show loading state while checking auth on login/signup pages
  const isAuthPage = pathname === '/login' || pathname === '/signup';
  if (isAuthPage && shouldCheckAuth && (isLoading || user)) {
    return null; // Show nothing during auth check
  }

  // Show the auth pages
  return <>{children}</>;
}
