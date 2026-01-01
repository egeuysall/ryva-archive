import type { Metadata } from 'next';
import { siteConfig } from './config';

interface PageMetadataProps {
  title: string;
  description: string;
  keywords?: string[];
  ogImage?: string;
  noIndex?: boolean;
  canonical?: string;
  type?: 'website' | 'article';
  publishedTime?: string;
  authors?: string[];
}

/**
 * Creates consistent metadata for pages
 */
export function createPageMetadata({
  title,
  description,
  keywords = [],
  ogImage,
  noIndex = false,
  canonical,
  type = 'website',
  publishedTime,
  authors,
}: PageMetadataProps): Metadata {
  const imageUrl = ogImage || siteConfig.ogImage;

  return {
    title,
    description,
    keywords: keywords.length > 0 ? keywords : undefined,
    authors: authors ? authors.map(name => ({ name })) : undefined,
    ...(canonical && {
      alternates: {
        canonical,
      },
    }),
    openGraph: {
      type,
      title: `${title} | ${siteConfig.name}`,
      description,
      url: canonical,
      siteName: siteConfig.name,
      images: [
        {
          url: imageUrl,
          width: 1200,
          height: 630,
          alt: title,
        },
      ],
      ...(type === 'article' &&
        publishedTime && {
          publishedTime,
        }),
    },
    twitter: {
      card: 'summary_large_image',
      title: `${title} | ${siteConfig.name}`,
      description,
      creator: siteConfig.creator,
      images: [imageUrl],
    },
    robots: noIndex
      ? {
          index: false,
          follow: false,
        }
      : {
          index: true,
          follow: true,
          googleBot: {
            index: true,
            follow: true,
            'max-video-preview': -1,
            'max-image-preview': 'large',
            'max-snippet': -1,
          },
        },
  };
}

interface DocMetadataProps {
  title: string;
  description: string;
  category: string;
  slug: string;
  keywords?: string[];
}

/**
 * Creates metadata for documentation pages
 */
export function createDocMetadata({
  title,
  description,
  category,
  slug,
  keywords = [],
}: DocMetadataProps): Metadata {
  const formattedCategory = formatCategoryName(category);
  const docTitle = `${title} - ${formattedCategory} Docs`;

  return createPageMetadata({
    title: docTitle,
    description,
    keywords: ['documentation', 'guide', 'reference', category, ...keywords],
    ogImage: '/images/og-docs.png',
    canonical: `${siteConfig.url}/docs/${category}/${slug}`,
  });
}

interface BlogMetadataProps {
  title: string;
  description: string;
  slug: string;
  author?: string;
  publishedAt?: string;
  coverImage?: string;
  keywords?: string[];
}

/**
 * Creates metadata for blog posts
 */
export function createBlogMetadata({
  title,
  description,
  slug,
  author,
  publishedAt,
  coverImage,
  keywords = [],
}: BlogMetadataProps): Metadata {
  return createPageMetadata({
    title,
    description,
    keywords: ['blog', 'article', ...keywords],
    ogImage: coverImage || '/images/og-blog.png',
    canonical: `${siteConfig.url}/blog/${slug}`,
    type: 'article',
    publishedTime: publishedAt,
    authors: author ? [author] : undefined,
  });
}

/**
 * Format category name for display
 */
function formatCategoryName(name: string): string {
  return name
    .split('-')
    .map(word => word.charAt(0).toUpperCase() + word.slice(1))
    .join(' ');
}

/**
 * Format document name for display
 */
export function formatDocName(name: string): string {
  return name
    .split('_')
    .map(word => word.charAt(0).toUpperCase() + word.slice(1))
    .join(' ');
}
