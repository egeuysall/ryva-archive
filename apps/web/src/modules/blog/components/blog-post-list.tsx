import { Post } from '@/sanity/lib/types';
import { BlogPostCard } from './blog-post-card';

interface BlogPostListProps {
  posts: Post[];
  emptyMessage?: string;
}

export function BlogPostList({
  posts,
  emptyMessage = 'No posts yet. Check back soon!',
}: BlogPostListProps) {
  if (posts.length === 0) {
    return (
      <div className="text-center py-12">
        <p className="text-muted-foreground text-sm">{emptyMessage}</p>
      </div>
    );
  }

  return (
    <div className="grid gap-8">
      {posts.map(post => (
        <BlogPostCard key={post._id} post={post} />
      ))}
    </div>
  );
}
