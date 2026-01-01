import Link from 'next/link';
import { readdir } from 'fs/promises';
import { join } from 'path';
import { Card } from '@/components/ui/card';
import { Separator } from '@/components/ui/separator';
import { createPageMetadata } from '@/lib/metadata';

export const metadata = createPageMetadata({
  title: 'Documentation',
  description:
    'Complete developer documentation for Ryva - guides, API references, tutorials, and best practices.',
  keywords: ['documentation', 'developer guides', 'API reference', 'tutorials', 'developer tools'],
  ogImage: '/images/og-docs.png',
  canonical: 'https://ryva.dev/docs',
});

async function getDocStructure() {
  const docsPath = join(process.cwd(), '../../docs');

  try {
    const categories = await readdir(docsPath, { withFileTypes: true });

    const structure = await Promise.all(
      categories
        .filter(item => item.isDirectory())
        .map(async category => {
          const categoryPath = join(docsPath, category.name);
          const files = await readdir(categoryPath);

          return {
            name: category.name,
            docs: files
              .filter(file => file.endsWith('.mdx'))
              .map(file => ({
                name: file.replace('.mdx', ''),
                path: `/docs/${category.name}/${file.replace('.mdx', '')}`,
              })),
          };
        })
    );

    return structure.filter(cat => cat.docs.length > 0);
  } catch (error) {
    console.error('Error reading docs:', error);
    return [];
  }
}

function formatCategoryName(name: string): string {
  return name.charAt(0).toUpperCase() + name.slice(1);
}

function formatDocName(name: string): string {
  return name
    .split('_')
    .map(word => word.charAt(0).toUpperCase() + word.slice(1))
    .join(' ');
}

export default async function DocsPage() {
  const docStructure = await getDocStructure();

  return (
    <div className="space-y-8">
      <div className="mb-8">
        <h1 className="font-bold">Documentation</h1>
        <p className="text-muted-foreground">Developer documentation for Ryva</p>
      </div>
      <Separator />
      {docStructure.map(category => (
        <div key={category.name} className="space-y-4">
          <h2 className="font-semibold pb-2">{formatCategoryName(category.name)}</h2>
          <Separator />
          <ul className="flex flex-col gap-2 list-none m-0 p-0">
            {category.docs.map(doc => (
              <li key={doc.path}>
                <Link href={doc.path} className="block no-underline">
                  <Card className="p-3 hover:opacity-75 transition-opacity">
                    <span className="font-medium">{formatDocName(doc.name)}</span>
                  </Card>
                </Link>
              </li>
            ))}
          </ul>
        </div>
      ))}

      {docStructure.length === 0 && (
        <div className="text-center py-12 text-muted-foreground">
          <p>No documentation found.</p>
        </div>
      )}
    </div>
  );
}
