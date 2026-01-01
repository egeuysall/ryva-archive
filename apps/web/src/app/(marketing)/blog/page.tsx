import Link from 'next/link';
import { ArrowLeft } from 'lucide-react';
import { client } from '@/sanity/lib/client';
import { paginatedPostsQuery } from '@/sanity/lib/queries';
import { Post } from '@/sanity/lib/types';
import { BlogPostList } from '@/modules/blog/components/blog-post-list';
import { createPageMetadata } from '@/lib/metadata';
import {
  Pagination,
  PaginationContent,
  PaginationItem,
  PaginationLink,
  PaginationNext,
  PaginationPrevious,
  PaginationEllipsis,
} from '@/components/ui/pagination';

export const metadata = createPageMetadata({
  title: 'Blog',
  description:
    'Latest insights, updates, and resources from the Ryva team. Developer guides, product updates, and industry trends.',
  keywords: ['blog', 'articles', 'updates', 'developer insights', 'product news'],
  ogImage: '/images/og-blog.png',
  canonical: 'https://ryva.dev/blog',
});

export const revalidate = 60; // Revalidate every 60 seconds

const POSTS_PER_PAGE = 10;

interface PageProps {
  searchParams: Promise<{ page?: string }>;
}

async function getPaginatedPosts(page: number): Promise<{ posts: Post[]; total: number }> {
  const start = (page - 1) * POSTS_PER_PAGE;
  const end = start + POSTS_PER_PAGE;

  return client.fetch(paginatedPostsQuery, { start, end });
}

export default async function BlogPage({ searchParams }: PageProps) {
  const params = await searchParams;
  const currentPage = Number(params.page) || 1;
  const { posts, total } = await getPaginatedPosts(currentPage);
  const totalPages = Math.ceil(total / POSTS_PER_PAGE);

  return (
    <div className="min-h-screen py-12 px-4">
      <div className="max-w-4xl mx-auto">
        {/* Header */}
        <div className="mb-12">
          <Link
            href="/"
            className="text-sm text-primary hover:text-primary/80 mb-4 inline-flex items-center gap-1 transition-colors duration-200"
          >
            <ArrowLeft className="h-4 w-4" />
            Back to home
          </Link>
          <h1 className="text-4xl font-bold mb-4 mt-4">Blog</h1>
          <p className="text-lg text-muted-foreground">
            Latest insights, updates, and resources from the Ryva team.
          </p>
        </div>

        {/* Posts List */}
        <BlogPostList posts={posts} />

        {/* Pagination */}
        {totalPages > 1 && (
          <Pagination className="mt-12">
            <PaginationContent>
              {currentPage > 1 && (
                <PaginationItem>
                  <PaginationPrevious href={`/blog?page=${currentPage - 1}`} />
                </PaginationItem>
              )}

              {Array.from({ length: totalPages }, (_, i) => i + 1).map(page => {
                const showPage =
                  page === 1 ||
                  page === totalPages ||
                  (page >= currentPage - 1 && page <= currentPage + 1);

                if (!showPage) {
                  if (page === currentPage - 2 || page === currentPage + 2) {
                    return (
                      <PaginationItem key={page}>
                        <PaginationEllipsis />
                      </PaginationItem>
                    );
                  }
                  return null;
                }

                return (
                  <PaginationItem key={page}>
                    <PaginationLink href={`/blog?page=${page}`} isActive={page === currentPage}>
                      {page}
                    </PaginationLink>
                  </PaginationItem>
                );
              })}

              {currentPage < totalPages && (
                <PaginationItem>
                  <PaginationNext href={`/blog?page=${currentPage + 1}`} />
                </PaginationItem>
              )}
            </PaginationContent>
          </Pagination>
        )}
      </div>
    </div>
  );
}
