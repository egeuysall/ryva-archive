import type { NextConfig } from 'next';

const nextConfig: NextConfig = {
  // Enable React Compiler for better performance
  reactCompiler: true,

  // Strict mode helps identify potential problems
  reactStrictMode: true,

  // Production optimizations
  productionBrowserSourceMaps: false, // Disable in production for security
  poweredByHeader: false, // Remove X-Powered-By header for security

  // Compression
  compress: true,

  // Image optimization
  images: {
    formats: ['image/avif', 'image/webp'],
    minimumCacheTTL: 60,
    dangerouslyAllowSVG: true,
    contentDispositionType: 'attachment',
    contentSecurityPolicy: "default-src 'self'; script-src 'none'; sandbox;",
    remotePatterns: [
      // Add your CDN/image domains here
      // {
      //   protocol: 'https',
      //   hostname: 'cdn.yourdomain.com',
      //   pathname: '/images/**',
      // },
    ],
  },

  // Security headers
  async headers() {
    return [
      {
        source: '/:path*',
        headers: [
          // Security Headers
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
            value: 'camera=(), microphone=(), geolocation=(), interest-cohort=()',
          },
          // Content Security Policy - adjust based on your needs
          {
            key: 'Content-Security-Policy',
            value:
              "default-src 'self'; script-src 'self' 'unsafe-eval' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data: https:; font-src 'self' data:; connect-src 'self' https:; frame-ancestors 'self';",
          },
        ],
      },
    ];
  },

  // Experimental features
  experimental: {
    // Optimize package imports for better performance
    optimizePackageImports: ['lucide-react', '@tanstack/react-query', 'zustand'],

    // Improve Server Actions reliability
    serverActions: {
      bodySizeLimit: '2mb',
      allowedOrigins: [
        // Add your production domains here
        // 'yourdomain.com',
        // 'www.yourdomain.com',
      ],
    },
  },

  // TypeScript
  typescript: {
    // Fail build on type errors in production
    ignoreBuildErrors: false,
  },

  // Redirects
  async redirects() {
    return [
      // Add common redirects here
      // {
      //   source: '/old-path',
      //   destination: '/new-path',
      //   permanent: true,
      // },
    ];
  },

  // Rewrites for API proxying (optional)
  async rewrites() {
    return [
      // Example: Proxy API requests to backend
      // {
      //   source: '/api/:path*',
      //   destination: process.env.NEXT_PUBLIC_API_URL + '/api/:path*',
      // },
    ];
  },

  // Output configuration
  output: 'standalone', // For Docker deployment

  // Environment variables validation (optional but recommended)
  // env: {
  //   NEXT_PUBLIC_API_URL: process.env.NEXT_PUBLIC_API_URL!,
  // },
};

export default nextConfig;
