import { NextResponse } from 'next/server';
import type { NextRequest } from 'next/server';
import { createClient } from '@/lib/supabase/server';

/**
 * Extract subdomain from hostname
 */
function getSubdomain(hostname: string): string | null {
  // Development
  if (hostname === 'localhost' || hostname === '127.0.0.1') {
    return null;
  }

  // Check for subdomain.localhost pattern (local dev with wildcard)
  if (hostname.includes('.localhost')) {
    const parts = hostname.split('.');
    if (parts.length >= 2 && parts[0] !== 'www') {
      return parts[0];
    }
    return null;
  }

  // Production - check for subdomain.ryva.dev or subdomain.yourdomain.com
  const parts = hostname.split('.');
  if (parts.length >= 3) {
    const subdomain = parts[0];
    // Ignore www and app subdomains (these are main app)
    if (subdomain !== 'www' && subdomain !== 'app') {
      return subdomain;
    }
  }

  return null;
}

export async function middleware(request: NextRequest) {
  const hostname = request.headers.get('host') || '';
  const subdomain = getSubdomain(hostname);
  const pathname = request.nextUrl.pathname;

  // Public paths that don't require subdomain validation
  const isPublicPath =
    pathname.startsWith('/login') ||
    pathname.startsWith('/signup') ||
    pathname.startsWith('/onboarding') ||
    pathname.startsWith('/_next') ||
    pathname.startsWith('/api') ||
    pathname.startsWith('/monitoring');

  // If there's a subdomain and user is accessing protected routes, validate access
  if (subdomain && !isPublicPath) {
    try {
      const supabase = await createClient();
      const {
        data: { session },
      } = await supabase.auth.getSession();

      if (session) {
        // Fetch user's organizations to validate subdomain access
        const response = await fetch(`${process.env.NEXT_PUBLIC_API_URL}/v1/auth/me`, {
          headers: {
            Authorization: `Bearer ${session.access_token}`,
          },
          cache: 'no-store',
        });

        if (response.ok) {
          const userData = await response.json();
          const organizations = userData.data?.organizations || [];

          // Check if user has access to this subdomain
          const hasAccess = organizations.some(
            (org: { organization_slug: string | null }) =>
              org.organization_slug?.toLowerCase() === subdomain.toLowerCase()
          );

          if (!hasAccess) {
            // User doesn't have access to this subdomain - redirect to main app
            const url = request.nextUrl.clone();
            const baseDomain = hostname.split('.').slice(-2).join('.');

            // Redirect to main domain (no subdomain)
            if (process.env.NODE_ENV === 'production') {
              url.host = baseDomain;
            } else {
              url.host = 'localhost:3000';
            }
            url.pathname = '/app';
            url.searchParams.set('error', 'unauthorized_subdomain');

            return NextResponse.redirect(url);
          }
        }
      } else {
        // Not logged in, redirect to login on main domain
        const url = request.nextUrl.clone();
        const baseDomain = hostname.split('.').slice(-2).join('.');

        if (process.env.NODE_ENV === 'production') {
          url.host = baseDomain;
        } else {
          url.host = 'localhost:3000';
        }
        url.pathname = '/login';
        url.searchParams.set('redirect', request.url);

        return NextResponse.redirect(url);
      }
    } catch (error) {
      console.error('Middleware error:', error);
      // On error, allow through but log it
    }
  }

  // Clone the response
  const response = NextResponse.next();

  // Add subdomain to headers so it's available in server components
  if (subdomain) {
    response.headers.set('x-organization-subdomain', subdomain);
  }

  return response;
}

export const config = {
  matcher: [
    /*
     * Match all request paths except for the ones starting with:
     * - api (API routes)
     * - _next/static (static files)
     * - _next/image (image optimization files)
     * - favicon.ico (favicon file)
     * - public folder files
     */
    '/((?!api|_next/static|_next/image|favicon.ico|.*\\.(?:svg|png|jpg|jpeg|gif|webp)$).*)',
  ],
};
