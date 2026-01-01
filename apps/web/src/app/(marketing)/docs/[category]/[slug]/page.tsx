import { readFile, readdir } from 'fs/promises';
import { join } from 'path';
import { notFound } from 'next/navigation';
import { MDXRemote } from 'next-mdx-remote/rsc';
import { getMDXComponents } from '@/../mdx-components';
import Link from 'next/link';
import { ArrowLeft } from 'lucide-react';
import { Separator } from '@/components/ui/separator';
import { createDocMetadata, formatDocName } from '@/lib/metadata';
import { parseMDXFrontmatter, extractDescriptionFromContent } from '@/lib/mdx-utils';
import { generateBreadcrumbSchema, StructuredData } from '@/lib/structured-data';
import { siteConfig } from '@/lib/config';
import type { Metadata } from 'next';

interface PageProps {
  params: Promise<{
    category: string;
    slug: string;
  }>;
}

async function getDocContent(category: string, slug: string) {
  const docsPath = join(process.cwd(), '..', '..', 'docs', category, `${slug}.mdx`);
  try {
    const content = await readFile(docsPath, 'utf-8');
    return content;
  } catch (error) {
    console.error('Error reading doc:', error);
    return null;
  }
}

export async function generateMetadata({ params }: PageProps): Promise<Metadata> {
  const { category, slug } = await params;
  const content = await getDocContent(category, slug);

  if (!content) {
    return {};
  }

  const { frontmatter, content: mdxContent } = parseMDXFrontmatter(content);

  // Use frontmatter title or generate from slug
  const title = frontmatter.title || formatDocName(slug);

  // Use frontmatter description or extract from content
  const description = frontmatter.description || extractDescriptionFromContent(mdxContent);

  // Use frontmatter keywords or empty array
  const keywords = frontmatter.keywords || [];

  return createDocMetadata({
    title,
    description,
    category,
    slug,
    keywords,
  });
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
    console.log('Generated params:', flatParams);
    return flatParams;
  } catch (error) {
    console.error('Error generating static params:', error);
    return [];
  }
}

function formatCategoryName(name: string): string {
  return name
    .split('-')
    .map(word => word.charAt(0).toUpperCase() + word.slice(1))
    .join(' ');
}

export default async function DocPage({ params }: PageProps) {
  const { category, slug } = await params;

  console.log('Loading doc:', { category, slug });

  const content = await getDocContent(category, slug);

  if (!content) {
    notFound();
  }

  const { frontmatter } = parseMDXFrontmatter(content);
  const title = frontmatter.title || formatDocName(slug);

  // Generate breadcrumb schema
  const breadcrumbSchema = generateBreadcrumbSchema([
    { name: 'Home', url: siteConfig.url },
    { name: 'Documentation', url: `${siteConfig.url}/docs` },
    { name: formatCategoryName(category), url: `${siteConfig.url}/docs#${category}` },
    { name: title, url: `${siteConfig.url}/docs/${category}/${slug}` },
  ]);

  return (
    <>
      <StructuredData data={breadcrumbSchema} />
      <div className="space-y-6">
        <Link href="/docs" className="flex gap-1 items-center text-sm">
          <ArrowLeft size={16} />
          Back to Documentation
        </Link>
        <Separator />
        <article className="prose prose-invert prose-neutral max-w-none">
          <MDXRemote source={content} components={getMDXComponents({})} />
        </article>
      </div>
    </>
  );
}
