import type { Metadata } from 'next';
import { HomeClient } from './home-client';

export const metadata: Metadata = {
  title: 'Join the Waitlist',
  description:
    'Stop Losing Focus. Start Building Faster. All your projects in one intelligent workspace. No tab chaos, no context switching. Join 500+ developers already waiting.',
  openGraph: {
    title: 'Join the Waitlist - Ryva',
    description:
      'Stop Losing Focus. Start Building Faster. All your projects in one intelligent workspace.',
    type: 'website',
  },
  twitter: {
    card: 'summary_large_image',
    title: 'Join the Waitlist - Ryva',
    description:
      'Stop Losing Focus. Start Building Faster. All your projects in one intelligent workspace.',
  },
  keywords: [
    'productivity',
    'developer tools',
    'workspace',
    'project management',
    'focus',
    'development environment',
  ],
};

export default function HomePage() {
  return <HomeClient />;
}
