import MDXLayout from '@/components/mdx-layout';
import { Metadata } from 'next';

export const metadata: Metadata = {
  title: 'Privacy Policy',
  description: 'Privacy Policy for Ryva',
};

export default function Layout({ children }: { children: React.ReactNode }) {
  return <MDXLayout>{children}</MDXLayout>;
}
