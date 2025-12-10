import MDXLayout from '@/components/mdx-layout';
import { Metadata } from 'next';

export const metadata: Metadata = {
  title: 'Terms of Service',
  description: 'Terms of Service for Ryva',
};

export default function Layout({ children }: { children: React.ReactNode }) {
  return <MDXLayout>{children}</MDXLayout>;
}
