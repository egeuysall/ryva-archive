import MDXLayout from '@/components/mdx-layout';
import { createPageMetadata } from '@/lib/metadata';

export const metadata = createPageMetadata({
  title: 'Privacy Policy',
  description:
    'Learn how Ryva collects, uses, and protects your personal information and data privacy.',
  noIndex: true, // Legal pages typically not indexed
});

export default function Layout({ children }: { children: React.ReactNode }) {
  return <MDXLayout>{children}</MDXLayout>;
}
