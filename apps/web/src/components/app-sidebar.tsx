'use client';

import * as React from 'react';
import { LayoutDashboard, Settings, FolderKanban, Mail } from 'lucide-react';

import { NavMain } from '@/components/nav-main';
import { NavUser } from '@/components/nav-user';
import { TeamSwitcher } from '@/components/team-switcher';
import {
  Sidebar,
  SidebarContent,
  SidebarFooter,
  SidebarHeader,
  SidebarRail,
} from '@/components/ui/sidebar';
import { useUser } from '@/modules/auth/hooks/use-auth-api';
import { createClient } from '@/lib/supabase/client';
import { useQueryClient } from '@tanstack/react-query';

const navMain = [
  {
    title: 'Dashboard',
    url: '/app',
    icon: LayoutDashboard,
  },
  {
    title: 'Projects',
    url: '/app/projects',
    icon: FolderKanban,
    items: [
      {
        title: 'All Projects',
        url: '/app/projects',
      },
    ],
  },
  {
    title: 'Invitations',
    url: '/app/invitations',
    icon: Mail,
  },
  {
    title: 'Settings',
    url: '/app/settings',
    icon: Settings,
  },
];

export function AppSidebar({ ...props }: React.ComponentProps<typeof Sidebar>) {
  const { data: userData } = useUser();
  const queryClient = useQueryClient();

  const handleLogout = async () => {
    const supabase = createClient();
    await supabase.auth.signOut();
    queryClient.clear();
    window.location.href = '/login';
  };

  // Transform user data for NavUser
  const user = userData
    ? {
        name: userData.full_name || (userData.email ? userData.email.split('@')[0] : 'User'),
        email: userData.email || '',
        avatar:
          userData.avatar_url && userData.avatar_url.trim() !== ''
            ? userData.avatar_url
            : undefined,
      }
    : {
        name: 'User',
        email: '',
        avatar: undefined,
      };

  return (
    <Sidebar collapsible="icon" variant="inset" {...props}>
      <SidebarHeader>
        <TeamSwitcher />
      </SidebarHeader>
      <SidebarContent>
        <NavMain items={navMain} />
      </SidebarContent>
      <SidebarFooter>
        <NavUser user={user} onLogout={handleLogout} />
      </SidebarFooter>
      <SidebarRail />
    </Sidebar>
  );
}
