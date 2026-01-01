import Link from 'next/link';
import { notFound } from 'next/navigation';
import { ArrowLeft } from 'lucide-react';
import { client } from '@/sanity/lib/client';
import { postBySlugQuery, postsQuery } from '@/sanity/lib/queries';
import { Post } from '@/sanity/lib/types';
import { OptimizedImage } from '@/components/ui/optimized-image';
import { Badge } from '@/components/ui/badge';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { PortableText, PortableTextComponents } from 'next-sanity';
import { urlFor } from '@/sanity/lib/image';
import { createBlogMetadata } from '@/lib/metadata';
import { generateArticleSchema, StructuredData } from '@/lib/structured-data';
import { siteConfig } from '@/lib/config';
import type { Metadata } from 'next';

export const revalidate = 3600; // Revalidate every hour

const portableTextComponents: PortableTextComponents = {
  types: {
    image: ({ value }) => {
      if (!value?.asset?._ref) {
        return null;
      }
      return (
        <div className="relative w-full my-8">
          <OptimizedImage
            src={urlFor(value).url()}
            alt={value.alt || 'Blog post image'}
            width={800}
            height={600}
            className="rounded-lg"
          />
          {value.caption && (
            <p className="text-sm text-muted-foreground text-center mt-2 italic">{value.caption}</p>
          )}
        </div>
      );
    },
  },
};

interface PageProps {
  params: Promise<{ slug: string }>;
}

async function getPost(slug: string): Promise<Post | null> {
  return client.fetch(postBySlugQuery, { slug });
}

// Generate static params for all posts
export async function generateStaticParams() {
  const posts: Post[] = await client.fetch(postsQuery);
  return posts.map(post => ({
    slug: post.slug.current,
  }));
}

// Generate metadata for SEO
export async function generateMetadata({ params }: PageProps): Promise<Metadata> {
  const { slug } = await params;
  const post = await getPost(slug);

  if (!post) {
    return {
      title: 'Post Not Found',
    };
  }

  return createBlogMetadata({
    title: post.title,
    description: post.excerpt || `Read ${post.title} on the Ryva blog`,
    slug,
    author: post.author?.name,
    publishedAt: post.publishedAt,
    coverImage: post.mainImage?.asset?.url,
    keywords: post.categories?.map(cat => cat.title) || [],
  });
}

export default async function BlogPostPage({ params }: PageProps) {
  const { slug } = await params;
  const post = await getPost(slug);

  if (!post) {
    notFound();
  }

  // Generate article schema
  const articleSchema = generateArticleSchema({
    title: post.title,
    description: post.excerpt || post.title,
    url: `${siteConfig.url}/blog/${slug}`,
    publishedAt: post.publishedAt,
    author: post.author?.name,
    imageUrl: post.mainImage?.asset?.url,
  });

  return (
    <>
      <StructuredData data={articleSchema} />
      <div className="min-h-screen py-12 px-4">
        <article className="max-w-3xl mx-auto">
          {/* Back link */}
          <Link
            href="/blog"
            className="text-sm text-primary hover:text-primary/80 mb-8 inline-flex items-center gap-1 transition-colors duration-200"
          >
            <ArrowLeft className="h-4 w-4" />
            Back to blog
          </Link>

          {/* Header */}
          <header className="mb-8">
            {/* Categories */}
            {post.categories && post.categories.length > 0 && (
              <div className="flex flex-wrap gap-2 mb-4">
                {post.categories.map(category => (
                  <Badge key={category._id} variant="secondary">
                    {category.title}
                  </Badge>
                ))}
              </div>
            )}

            {/* Title */}
            <h1 className="mb-4">{post.title}</h1>

            {/* Meta */}
            <div className="flex items-center gap-4 text-muted-foreground">
              {post.author?.name && (
                <Avatar>
                  <AvatarImage src={post.author.image?.asset?.url} alt={post.author.name} />
                  <AvatarFallback>
                    {post.author.name
                      .split(' ')
                      .map(n => n[0])
                      .join('')
                      .toUpperCase()
                      .slice(0, 2)}
                  </AvatarFallback>
                </Avatar>
              )}
              <div className="flex flex-col gap-1">
                {post.author?.name && <span className="text-foreground">{post.author.name}</span>}
                {post.publishedAt && (
                  <time dateTime={post.publishedAt} className="text-sm">
                    {new Date(post.publishedAt).toLocaleDateString('en-US', {
                      year: 'numeric',
                      month: 'long',
                      day: 'numeric',
                    })}
                  </time>
                )}
              </div>
            </div>
          </header>

          {post.mainImage?.asset?.url && (
            <div className="relative aspect-video rounded-lg overflow-hidden mb-8 bg-muted">
              <OptimizedImage
                src={post.mainImage.asset.url}
                alt={post.mainImage.alt || post.title}
                fill
                className="object-cover"
                priority
              />
            </div>
          )}

          {/* Content */}
          {post.body && (
            <div className="prose prose-invert prose-neutral max-w-none">
              <PortableText value={post.body} components={portableTextComponents} />
            </div>
          )}
        </article>
      </div>
    </>
  );
}
