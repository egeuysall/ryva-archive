import { MetadataRoute } from 'next';

export default function manifest(): MetadataRoute.Manifest {
  return {
    name: 'Ryva: All Your Projects in One Intelligent Workspace',
    short_name: 'Ryva',
    description:
      'Stop Losing Focus. Start Building Faster. All your projects in one intelligent workspace. No tab chaos, no context switching.',
    start_url: '/',
    display: 'standalone',
    background_color: '#0a0a0a',
    theme_color: '#0a0a0a',
    icons: [
      {
        src: '/images/brand/logo.png',
        sizes: '192x192',
        type: 'image/png',
        purpose: 'maskable',
      },
      {
        src: '/images/brand/logo.png',
        sizes: '512x512',
        type: 'image/png',
        purpose: 'maskable',
      },
      {
        src: '/images/brand/logo.png',
        sizes: 'any',
        type: 'image/png',
        purpose: 'any',
      },
    ],
    categories: ['productivity', 'development', 'utilities'],
    orientation: 'portrait-primary',
    dir: 'ltr',
    lang: 'en-US',
  };
}
