import Link from 'next/link';
import { Post } from '@/sanity/lib/types';
import { OptimizedImage } from '@/components/ui/optimized-image';
import { Card } from '@/components/ui/card';

interface BlogPostCardProps {
  post: Post;
}

export function BlogPostCard({ post }: BlogPostCardProps) {
  return (
    <Link href={`/blog/${post.slug.current}`} className="no-underline group">
      <Card className="overflow-hidden transition-opacity hover:opacity-80">
        <div className="grid md:grid-cols-3 gap-6 p-6">
          {post.mainImage?.asset?.url && (
            <div className="relative aspect-video md:aspect-square rounded-lg overflow-hidden bg-muted">
              <OptimizedImage
                src={post.mainImage.asset.url}
                alt={post.mainImage.alt || post.title}
                fill
                className="object-cover"
              />
            </div>
          )}

          {/* Content */}
          <div
            className={`flex flex-col justify-center ${post.mainImage?.asset?.url ? 'md:col-span-2' : 'md:col-span-3'}`}
          >
            <h2 className="line-clamp-2">{post.title}</h2>

            {post.excerpt && (
              <p className="text-muted-foreground mb-4 line-clamp-2">{post.excerpt}</p>
            )}

            <div className="text-sm text-muted-foreground">
              {post.author?.name && <span>{post.author.name}</span>}
              {post.author?.name && post.publishedAt && <span> &middot; </span>}
              {post.publishedAt && (
                <time dateTime={post.publishedAt}>
                  {new Date(post.publishedAt).toLocaleDateString('en-US', {
                    year: 'numeric',
                    month: 'long',
                    day: 'numeric',
                  })}
                </time>
              )}
            </div>
          </div>
        </div>
      </Card>
    </Link>
  );
}
