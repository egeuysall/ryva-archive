'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { cn } from '@/lib/utils';
import { User, Building2, CreditCard, Settings } from 'lucide-react';

const settingsNavItems = [
  {
    title: 'Profile',
    href: '/app/settings',
    icon: User,
  },
  {
    title: 'Organizations',
    href: '/app/settings/organizations',
    icon: Building2,
  },
  {
    title: 'Billing',
    href: '/app/settings/billing',
    icon: CreditCard,
  },
  {
    title: 'Preferences',
    href: '/app/settings/preferences',
    icon: Settings,
  },
];

export default function SettingsLayout({ children }: { children: React.ReactNode }) {
  const pathname = usePathname();

  return (
    <div className="flex flex-col gap-6 lg:flex-row">
      <aside className="lg:w-64">
        <div className="space-y-2 mb-6">
          <h2 className="text-lg font-semibold">Settings</h2>
          <p className="text-sm text-muted-foreground">Manage your account and preferences</p>
        </div>
        <nav className="flex gap-2 lg:flex-col">
          {settingsNavItems.map(item => {
            const isActive = pathname === item.href;
            const Icon = item.icon;

            return (
              <Link
                key={item.href}
                href={item.href}
                className={cn(
                  'flex items-center gap-3 rounded-lg px-3 py-2 text-sm font-medium transition-colors no-underline',
                  isActive
                    ? 'bg-primary text-primary-foreground'
                    : 'text-muted-foreground hover:bg-muted hover:text-foreground'
                )}
              >
                <Icon className="h-4 w-4" />
                {item.title}
              </Link>
            );
          })}
        </nav>
      </aside>
      <main className="flex-1 min-w-0">{children}</main>
    </div>
  );
}
