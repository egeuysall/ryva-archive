import { withSentryConfig } from '@sentry/nextjs';
import createMDX from '@next/mdx';
import type { NextConfig } from 'next';
import path from 'path';

const nextConfig: NextConfig = {
  reactCompiler: true,
  reactStrictMode: true,
  productionBrowserSourceMaps: false,
  poweredByHeader: false,
  compress: true,

  // Set Turbopack root to workspace root
  turbopack: {
    root: path.resolve(__dirname, '../../'),
  },

  // Configure pageExtensions to include MDX files
  pageExtensions: ['js', 'jsx', 'md', 'mdx', 'ts', 'tsx'],

  images: {
    formats: ['image/avif', 'image/webp'],
    minimumCacheTTL: 60,
    qualities: [75, 90],
    dangerouslyAllowSVG: true,
    contentDispositionType: 'attachment',
    contentSecurityPolicy: "default-src 'self'; script-src 'none'; sandbox;",
    remotePatterns: [
      {
        protocol: 'https',
        hostname: 'cdn.sanity.io',
      },
    ],
  },

  async headers() {
    return [
      {
        source: '/:path*',
        headers: [
          {
            key: 'X-DNS-Prefetch-Control',
            value: 'on',
          },
          {
            key: 'Strict-Transport-Security',
            value: 'max-age=63072000; includeSubDomains; preload',
          },
          {
            key: 'X-Frame-Options',
            value: 'SAMEORIGIN',
          },
          {
            key: 'X-Content-Type-Options',
            value: 'nosniff',
          },
          {
            key: 'X-XSS-Protection',
            value: '1; mode=block',
          },
          {
            key: 'Referrer-Policy',
            value: 'origin-when-cross-origin',
          },
          {
            key: 'Permissions-Policy',
            value: 'camera=(), microphone=(), geolocation=()',
          },
          {
            key: 'Content-Security-Policy',
            value:
              process.env.NODE_ENV === 'development'
                ? "default-src 'self'; script-src 'self' 'unsafe-eval' 'unsafe-inline' https://js.hcaptcha.com https://hcaptcha.com https://*.hcaptcha.com https://va.vercel-scripts.com https://core.sanity-cdn.com https://js.stripe.com https://hooks.stripe.com; style-src 'self' 'unsafe-inline'; img-src 'self' data: https: blob: https://*.hcaptcha.com; font-src 'self' data:; connect-src 'self' http://localhost:* https: wss: https://*.hcaptcha.com https://api.stripe.com; frame-src 'self' https://*.hcaptcha.com https://js.stripe.com https://hooks.stripe.com; frame-ancestors 'self'; worker-src 'self' blob:;"
                : "default-src 'self'; script-src 'self' 'unsafe-eval' 'unsafe-inline' https://js.hcaptcha.com https://hcaptcha.com https://*.hcaptcha.com https://va.vercel-scripts.com https://core.sanity-cdn.com https://js.stripe.com https://hooks.stripe.com; style-src 'self' 'unsafe-inline'; img-src 'self' data: https: blob: https://*.hcaptcha.com; font-src 'self' data:; connect-src 'self' https: wss: https://*.hcaptcha.com https://api.stripe.com; frame-src 'self' https://*.hcaptcha.com https://js.stripe.com https://hooks.stripe.com; frame-ancestors 'self'; worker-src 'self' blob:;",
          },
        ],
      },
    ];
  },

  experimental: {
    optimizePackageImports: ['lucide-react', '@tanstack/react-query', 'zustand'],
    serverActions: {
      bodySizeLimit: '2mb',
      allowedOrigins: [],
    },
  },

  typescript: {
    ignoreBuildErrors: false,
  },

  async redirects() {
    return [];
  },

  async rewrites() {
    return [];
  },

  // Enable wildcard domains for multi-tenancy
  // This allows *.ryva.dev and *.localhost to work (excluding api.ryva.dev which is handled by API service)
  skipTrailingSlashRedirect: true,
  skipProxyUrlNormalize: true,

  // TEMPORARILY DISABLED: standalone output may cause middleware build issues in Next.js 16
  // output: 'standalone',
};

// Configure MDX
const withMDX = createMDX({
  // Add markdown plugins here, as desired
  options: {
    remarkPlugins: [],
    rehypePlugins: [],
  },
});

// Merge MDX config with Next.js config, then wrap with Sentry
export default withSentryConfig(withMDX(nextConfig), {
  // For all available options, see:
  // https://www.npmjs.com/package/@sentry/webpack-plugin#options

  org: 'ege-uysal',

  project: 'ryva-frontend',

  // Only print logs for uploading source maps in CI
  silent: !process.env.CI,

  // For all available options, see:
  // https://docs.sentry.io/platforms/javascript/guides/nextjs/manual-setup/

  // Upload a larger set of source maps for prettier stack traces (increases build time)
  widenClientFileUpload: true,

  // Automatically tree-shake Sentry logger statements to reduce bundle size
  webpack: {
    treeshake: {
      removeDebugLogging: true,
    },
    // Enables automatic instrumentation of Vercel Cron Monitors
    automaticVercelMonitors: true,
  },
});
