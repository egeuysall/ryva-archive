import { createServerClient } from '@supabase/ssr';
import { NextResponse } from 'next/server';
import type { NextRequest } from 'next/server';
import { isReservedSubdomain } from '@/lib/reserved-subdomains';

/**
 * Extract subdomain from hostname
 * Returns null if the subdomain is reserved or if there's no valid subdomain
 */
function getSubdomain(hostname: string): string | null {
  // Development
  if (hostname === 'localhost' || hostname === '127.0.0.1') {
    return null;
  }

  // Check for subdomain.localhost pattern (local dev with wildcard)
  if (hostname.includes('.localhost')) {
    const parts = hostname.split('.');
    if (parts.length >= 2) {
      const subdomain = parts[0];
      // Skip reserved subdomains
      if (!isReservedSubdomain(subdomain)) {
        return subdomain;
      }
    }
    return null;
  }

  // Production - check for subdomain.ryva.dev or subdomain.yourdomain.com
  const parts = hostname.split('.');
  if (parts.length >= 3) {
    const subdomain = parts[0];
    // Skip reserved subdomains (these are for system use)
    if (!isReservedSubdomain(subdomain)) {
      return subdomain;
    }
  }

  return null;
}

export async function proxy(request: NextRequest) {
  const hostname = request.headers.get('host') || '';
  const subdomain = getSubdomain(hostname);
  const { pathname } = request.nextUrl;

  // Create Supabase response with proper session handling
  let supabaseResponse = NextResponse.next({
    request,
  });

  const supabase = createServerClient(
    process.env.NEXT_PUBLIC_SUPABASE_URL!,
    process.env.NEXT_PUBLIC_SUPABASE_ANON_KEY!,
    {
      cookies: {
        getAll() {
          return request.cookies.getAll();
        },
        setAll(cookiesToSet) {
          cookiesToSet.forEach(({ name, value }) => request.cookies.set(name, value));
          supabaseResponse = NextResponse.next({
            request,
          });
          cookiesToSet.forEach(({ name, value, options }) =>
            supabaseResponse.cookies.set(name, value, options)
          );
        },
      },
    }
  );

  // IMPORTANT: Avoid writing any logic between createServerClient and
  // supabase.auth.getUser(). A simple mistake could make it very hard to debug
  // issues with users being randomly logged out.

  const {
    data: { user },
  } = await supabase.auth.getUser();

  // Public paths that don't require authentication
  const publicPaths = [
    '/login',
    '/signup',
    '/forgot-password',
    '/reset-password',
    '/auth/callback',
    '/',
    '/blog',
    '/docs',
    '/terms',
    '/privacy',
  ];

  const isPublicPath = publicPaths.some(
    path => pathname === path || pathname.startsWith(`${path}/`)
  );

  // Protected app routes
  const isAppRoute = pathname.startsWith('/app') || pathname.startsWith('/onboarding');

  // If there's a subdomain and user is accessing protected routes, validate subdomain access
  if (subdomain && !isPublicPath && user) {
    try {
      const session = (await supabase.auth.getSession()).data.session;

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
      }
    } catch (error) {
      console.error('Subdomain validation error:', error);
      // On error, allow through but log it
    }
  }

  // Redirect to login if accessing protected route without session
  if (isAppRoute && !user) {
    const url = request.nextUrl.clone();
    const baseDomain = hostname.split('.').slice(-2).join('.');

    // Redirect to main domain for login
    if (subdomain) {
      if (process.env.NODE_ENV === 'production') {
        url.host = baseDomain;
      } else {
        url.host = 'localhost:3000';
      }
    }

    url.pathname = '/login';
    // Only set redirect if it's not already /login or /signup to prevent loops
    if (pathname !== '/login' && pathname !== '/signup') {
      url.searchParams.set('redirect', pathname);
    }
    return NextResponse.redirect(url);
  }

  // Redirect to app if accessing auth pages with active session
  if ((pathname === '/login' || pathname === '/signup') && user) {
    const url = request.nextUrl.clone();
    url.pathname = '/app';
    return NextResponse.redirect(url);
  }

  // Add subdomain to headers so it's available in server components
  if (subdomain) {
    supabaseResponse.headers.set('x-organization-subdomain', subdomain);
  }

  // IMPORTANT: You *must* return the supabaseResponse object as it is. If you're
  // creating a new response object with NextResponse.next() make sure to:
  // 1. Pass the request in it, like so:
  //    const myNewResponse = NextResponse.next({ request })
  // 2. Copy over the cookies, like so:
  //    myNewResponse.cookies.setAll(supabaseResponse.cookies.getAll())
  // 3. Change the myNewResponse object to fit your needs, but avoid changing
  //    the cookies!
  // 4. Finally:
  //    return myNewResponse
  // If this is not done, you may be causing the browser and server to go out
  // of sync and terminate the user's session prematurely!

  return supabaseResponse;
}

export const config = {
  matcher: [
    /*
     * Match all request paths except for the ones starting with:
     * - _next/static (static files)
     * - _next/image (image optimization files)
     * - favicon.ico (favicon file)
     * - images (public images)
     * - monitoring (Sentry tunnel)
     * - api (API routes)
     * - .*\.(?:svg|png|jpg|jpeg|gif|webp|ico)$ (image files)
     */
    '/((?!_next/static|_next/image|favicon.ico|images|monitoring|api|.*\\.(?:svg|png|jpg|jpeg|gif|webp|ico)$).*)',
  ],
};
