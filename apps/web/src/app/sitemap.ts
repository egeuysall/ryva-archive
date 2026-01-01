import { MetadataRoute } from 'next';
import { readdir } from 'fs/promises';
import { join } from 'path';
import { client } from '@/sanity/lib/client';
import { postsQuery } from '@/sanity/lib/queries';
import { Post } from '@/sanity/lib/types';

const baseUrl = 'https://ryva.dev';

async function getDocUrls() {
  try {
    const docsPath = join(process.cwd(), '..', '..', 'docs');
    const categories = await readdir(docsPath, { withFileTypes: true });

    const docUrls = await Promise.all(
      categories
        .filter(item => item.isDirectory())
        .map(async category => {
          const categoryPath = join(docsPath, category.name);
          const files = await readdir(categoryPath);

          return files
            .filter(file => file.endsWith('.mdx'))
            .map(file => ({
              url: `${baseUrl}/docs/${category.name}/${file.replace('.mdx', '')}`,
              lastModified: new Date(),
              changeFrequency: 'weekly' as const,
              priority: 0.7,
            }));
        })
    );

    return docUrls.flat();
  } catch (error) {
    console.error('Error reading docs for sitemap:', error);
    return [];
  }
}

async function getBlogUrls() {
  try {
    const posts: Post[] = await client.fetch(postsQuery);

    return posts.map(post => ({
      url: `${baseUrl}/blog/${post.slug.current}`,
      lastModified: post.publishedAt ? new Date(post.publishedAt) : new Date(),
      changeFrequency: 'monthly' as const,
      priority: 0.6,
    }));
  } catch (error) {
    console.error('Error fetching blog posts for sitemap:', error);
    return [];
  }
}

export default async function sitemap(): Promise<MetadataRoute.Sitemap> {
  const [docUrls, blogUrls] = await Promise.all([getDocUrls(), getBlogUrls()]);

  return [
    // Static pages
    {
      url: baseUrl,
      lastModified: new Date(),
      changeFrequency: 'daily',
      priority: 1.0,
    },
    {
      url: `${baseUrl}/docs`,
      lastModified: new Date(),
      changeFrequency: 'weekly',
      priority: 0.9,
    },
    {
      url: `${baseUrl}/blog`,
      lastModified: new Date(),
      changeFrequency: 'daily',
      priority: 0.8,
    },
    // Documentation pages
    ...docUrls,
    // Blog posts
    ...blogUrls,
  ];
}
