import MDXLayout from '@/components/mdx-layout';
import { createPageMetadata } from '@/lib/metadata';

export const metadata = createPageMetadata({
  title: 'Terms of Service',
  description: 'Read the terms and conditions for using Ryva platform and services.',
  noIndex: true, // Legal pages typically not indexed
});

export default function Layout({ children }: { children: React.ReactNode }) {
  return <MDXLayout>{children}</MDXLayout>;
}
