import { readFile, readdir } from 'fs/promises';
import { join } from 'path';
import { notFound } from 'next/navigation';
import { MDXRemote } from 'next-mdx-remote/rsc';
import Link from 'next/link';
import { ArrowLeft } from 'lucide-react';
import { Separator } from '@/components/ui/separator';

interface PageProps {
  params: Promise<{
    category: string;
    slug: string;
  }>;
}

async function getDocContent(category: string, slug: string) {
  // Go up two levels from apps/web/ to reach root, then into docs/
  const docsPath = join(process.cwd(), '..', '..', 'docs', category, `${slug}.mdx`);
  try {
    const content = await readFile(docsPath, 'utf-8');
    return content;
  } catch (error) {
    console.error('Error reading doc:', error);
    return null;
  }
}

export async function generateStaticParams() {
  const docsPath = join(process.cwd(), '..', '..', 'docs');
  try {
    const categories = await readdir(docsPath, { withFileTypes: true });
    const params = await Promise.all(
      categories
        .filter(item => item.isDirectory())
        .map(async category => {
          const categoryPath = join(docsPath, category.name);
          const files = await readdir(categoryPath);
          return files
            .filter(file => file.endsWith('.mdx'))
            .map(file => ({
              category: category.name,
              slug: file.replace('.mdx', ''),
            }));
        })
    );

    const flatParams = params.flat();
    console.log('Generated params:', flatParams); // Debug log
    return flatParams;
  } catch (error) {
    console.error('Error generating static params:', error);
    return [];
  }
}

export default async function DocPage({ params }: PageProps) {
  const { category, slug } = await params;

  console.log('Loading doc:', { category, slug }); // Debug log

  const content = await getDocContent(category, slug);

  if (!content) {
    notFound();
  }

  return (
    <div className="space-y-6">
      <Link href="/docs" className="flex gap-1 items-center text-sm">
        <ArrowLeft size={16} />
        Back to Documentation
      </Link>
      <Separator />
      <article>
        <MDXRemote source={content} />
      </article>
    </div>
  );
}
