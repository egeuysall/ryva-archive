'use client';

import * as React from 'react';
import {
  LayoutDashboard,
  Settings,
  Users,
  FolderKanban,
  LogOut,
  GalleryVerticalEnd,
} from 'lucide-react';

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
    title: 'Settings',
    url: '/app/settings',
    icon: Settings,
    items: [
      {
        title: 'Profile',
        url: '/app/settings',
      },
      {
        title: 'Organizations',
        url: '/app/settings/organizations',
      },
    ],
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

  // Transform organizations for TeamSwitcher
  const teams =
    userData?.organizations?.map(org => ({
      name: org.organization_name,
      logo: Users,
      plan: org.role === 'owner' ? 'Pro' : 'Member',
    })) || [];

  // Transform user data for NavUser
  const user = userData
    ? {
        name: userData.full_name || userData.email.split('@')[0],
        email: userData.email,
        avatar: userData.avatar_url || '',
      }
    : {
        name: 'User',
        email: '',
        avatar: '',
      };

  return (
    <Sidebar collapsible="icon" {...props}>
      <SidebarHeader>
        <TeamSwitcher teams={teams} />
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
