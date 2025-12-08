'use client';

import { usePathname } from 'next/navigation';
import {
  Breadcrumb,
  BreadcrumbItem,
  BreadcrumbList,
  BreadcrumbPage,
} from '@/components/ui/breadcrumb';

export function AppBreadcrumb() {
  const pathname = usePathname();

  // Map pathname to breadcrumb title
  const getBreadcrumbTitle = () => {
    if (pathname === '/app') return 'Dashboard';
    if (pathname === '/app/settings') return 'Settings';
    if (pathname === '/app/settings/organizations') return 'Organizations';
    if (pathname.startsWith('/app/settings')) return 'Settings';
    if (pathname.startsWith('/app/projects')) return 'Projects';

    // Default: capitalize the last segment
    const segments = pathname.split('/').filter(Boolean);
    const lastSegment = segments[segments.length - 1];
    return lastSegment.charAt(0).toUpperCase() + lastSegment.slice(1);
  };

  return (
    <Breadcrumb>
      <BreadcrumbList>
        <BreadcrumbItem>
          <BreadcrumbPage className="leading-none -mt-2">{getBreadcrumbTitle()}</BreadcrumbPage>
        </BreadcrumbItem>
      </BreadcrumbList>
    </Breadcrumb>
  );
}
