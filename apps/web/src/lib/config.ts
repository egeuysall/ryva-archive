export const siteConfig = {
  name: 'Ryva',
  description:
    'Stop Losing Focus. Start Building Faster. All your projects in one intelligent workspace. No tab chaos, no context switching.',
  url: process.env.NEXT_PUBLIC_SITE_URL || 'https://ryva.dev',
  apiUrl: process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080',
  ogImage: '/images/og-image.png',
  links: {
    twitter: 'https://x.com/getryva',
    github: 'https://github.com/egeuysall/ryva',
    linkedin: 'https://linkedin.com/company/getryva',
  },
  creator: '@getryva',
} as const;
