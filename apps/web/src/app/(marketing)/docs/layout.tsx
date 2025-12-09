import { redirect } from 'next/navigation';

export const metadata = {
  title: 'Documentation',
  description: 'Developer documentation for Ryva',
};

export default function DocsLayout({ children }: { children: React.ReactNode }) {
  // Only allow access in non-production environments
  if (process.env.NODE_ENV === 'production') {
    redirect('/app');
  }

  return (
    <div className="min-h-screen bg-background">
      <div className="mx-auto px-4 py-8 min-w-md md:min-w-2xl max-w-7xl">
        <div className="mb-8">
          <h1 className="font-bold">Documentation</h1>
          <p className="text-muted-foreground">Developer documentation for Ryva</p>
        </div>
        {children}
      </div>
    </div>
  );
}
