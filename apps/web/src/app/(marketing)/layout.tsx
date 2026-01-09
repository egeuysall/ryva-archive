'use client';

import { siteConfig } from '@/lib/config';
import { usePathname } from 'next/navigation';
import Link from 'next/link';

export default function MarketingLayout({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();
  const isHomePage = pathname === '/';
  const jsonLd = {
    '@context': 'https://schema.org',
    '@graph': [
      {
        '@type': 'WebSite',
        '@id': `${siteConfig.url}/#website`,
        url: siteConfig.url,
        name: siteConfig.name,
        description: siteConfig.description,
        publisher: {
          '@id': `${siteConfig.url}/#organization`,
        },
        inLanguage: 'en-US',
      },
      {
        '@type': 'Organization',
        '@id': `${siteConfig.url}/#organization`,
        name: siteConfig.name,
        url: siteConfig.url,
        logo: {
          '@type': 'ImageObject',
          url: `${siteConfig.url}/images/brand/logo.png`,
          width: 512,
          height: 512,
        },
        sameAs: [siteConfig.links.twitter, siteConfig.links.github, siteConfig.links.linkedin],
      },
      {
        '@type': 'WebPage',
        '@id': `${siteConfig.url}/#webpage`,
        url: siteConfig.url,
        name: `${siteConfig.name}: All Your Projects in One Intelligent Workspace`,
        isPartOf: {
          '@id': `${siteConfig.url}/#website`,
        },
        about: {
          '@id': `${siteConfig.url}/#organization`,
        },
        description: siteConfig.description,
        inLanguage: 'en-US',
      },
      {
        '@type': 'SoftwareApplication',
        name: siteConfig.name,
        applicationCategory: 'DeveloperApplication',
        offers: {
          '@type': 'Offer',
          price: '0',
          priceCurrency: 'USD',
          availability: 'https://schema.org/InStock',
        },
        operatingSystem: 'Web',
        description: siteConfig.description,
      },
    ],
  };

  return (
    <div className="min-h-screen flex flex-col">
      <script
        type="application/ld+json"
        dangerouslySetInnerHTML={{ __html: JSON.stringify(jsonLd) }}
      />
      <div className="flex-1 flex items-center justify-center">{children}</div>
      {!isHomePage && (
        <footer className="pb-6 space-y-2">
          <div className="flex items-center justify-center gap-2 text-center text-sm text-muted-foreground">
            <Link href="/blog" className="text-primary hover:text-primary/80 transition-colors">
              Blog
            </Link>
            <span>&middot;</span>
            <Link href="/privacy" className="text-primary hover:text-primary/80 transition-colors">
              Privacy
            </Link>
            <span>&middot;</span>
            <Link href="/terms" className="text-primary hover:text-primary/80 transition-colors">
              Terms
            </Link>
            <span>&middot;</span>
            <Link
              href="https://status.ryva.dev"
              className="text-primary hover:text-primary/80 transition-colors"
            >
              Status
            </Link>
          </div>
          <p className="text-center text-sm text-muted-foreground">
            &copy; {new Date().getFullYear()} Ryva. All rights reserved.
          </p>
        </footer>
      )}
    </div>
  );
}
