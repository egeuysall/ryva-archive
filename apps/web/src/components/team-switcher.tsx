'use client';

import * as React from 'react';
import { ChevronsUpDown, Plus, Building2 } from 'lucide-react';
import { useOrganization } from '@/contexts/organization-context';
import { CreateOrganizationDialog } from '@/modules/organizations/components/create-organization-dialog';
import { Badge } from '@/components/ui/badge';
import type { OrganizationMembership } from '@/lib/api/types';

import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuSeparator,
  DropdownMenuShortcut,
  DropdownMenuTrigger,
} from '@/components/ui/dropdown-menu';
import {
  SidebarMenu,
  SidebarMenuButton,
  SidebarMenuItem,
  useSidebar,
} from '@/components/ui/sidebar';

export function TeamSwitcher() {
  const { isMobile } = useSidebar();
  const { activeOrganization, setActiveOrganization, organizations, isLoading } = useOrganization();

  const [createDialogOpen, setCreateDialogOpen] = React.useState(false);

  // Determine active workspace display
  const activeWorkspace = React.useMemo(() => {
    if (!activeOrganization) {
      return {
        name: 'No Organization',
        logo: Building2,
        plan: 'Free',
      };
    }

    return {
      name: activeOrganization.organization_name,
      logo: Building2,
      plan:
        activeOrganization.organization_plan.charAt(0).toUpperCase() +
        activeOrganization.organization_plan.slice(1),
    };
  }, [activeOrganization]);

  const handleWorkspaceSwitch = (orgId: string) => {
    const org = organizations.find(o => o.organization_id === orgId);
    if (org) {
      setActiveOrganization(org);
    }
  };

  const handleCreateSuccess = () => {
    // The user query will be invalidated automatically
    // and the new organization will appear in the list
  };

  // Memoize organizations to prevent unnecessary re-renders
  const memoizedOrganizations = React.useMemo(() => organizations, [organizations]);

  if (isLoading) {
    return (
      <SidebarMenu>
        <SidebarMenuItem>
          <SidebarMenuButton size="lg" disabled>
            <div className="flex aspect-square size-8 items-center justify-center rounded-lg bg-sidebar-primary/50 text-sidebar-primary-foreground/50">
              <Building2 className="size-4" />
            </div>
            <div className="grid flex-1 text-left text-sm leading-tight">
              <span className="truncate font-semibold text-muted-foreground">Loading...</span>
            </div>
          </SidebarMenuButton>
        </SidebarMenuItem>
      </SidebarMenu>
    );
  }

  return (
    <>
      <SidebarMenu>
        <SidebarMenuItem>
          <DropdownMenu>
            <DropdownMenuTrigger asChild>
              <SidebarMenuButton
                size="lg"
                className="data-[state=open]:bg-sidebar-accent data-[state=open]:text-sidebar-accent-foreground"
              >
                <div className="flex aspect-square size-8 items-center justify-center rounded-lg bg-sidebar-primary text-sidebar-primary-foreground">
                  <activeWorkspace.logo className="size-4" />
                </div>
                <div className="grid flex-1 text-left text-sm leading-tight">
                  <span className="truncate font-semibold">{activeWorkspace.name}</span>
                  <span className="truncate text-xs">{activeWorkspace.plan}</span>
                </div>
                <ChevronsUpDown className="ml-auto" />
              </SidebarMenuButton>
            </DropdownMenuTrigger>
            <DropdownMenuContent
              className="w-[--radix-dropdown-menu-trigger-width] min-w-56 rounded-lg"
              align="start"
              side={isMobile ? 'bottom' : 'right'}
              sideOffset={4}
            >
              <DropdownMenuLabel className="text-xs text-muted-foreground">
                Organizations
              </DropdownMenuLabel>

              {memoizedOrganizations.map((org: OrganizationMembership, index: number) => (
                <DropdownMenuItem
                  key={org.organization_id}
                  onClick={() => handleWorkspaceSwitch(org.organization_id)}
                  className="gap-2 p-2"
                >
                  <div className="flex size-6 items-center justify-center rounded-sm border">
                    <Building2 className="size-4 shrink-0" />
                  </div>
                  <div className="flex flex-1 items-center gap-2">
                    <span className="flex-1">{org.organization_name}</span>
                    <Badge
                      variant={org.organization_plan === 'team' ? 'default' : 'outline'}
                      className="text-xs"
                    >
                      {org.organization_plan.charAt(0).toUpperCase() +
                        org.organization_plan.slice(1)}
                    </Badge>
                  </div>
                  {index < 9 && <DropdownMenuShortcut>⌘{index + 1}</DropdownMenuShortcut>}
                </DropdownMenuItem>
              ))}

              <DropdownMenuSeparator />

              {/* Create Organization */}
              <DropdownMenuItem className="gap-2 p-2" onClick={() => setCreateDialogOpen(true)}>
                <div className="flex size-6 items-center justify-center rounded-md border bg-background">
                  <Plus className="size-4" />
                </div>
                <div className="font-medium text-muted-foreground">Create organization</div>
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </SidebarMenuItem>
      </SidebarMenu>

      <CreateOrganizationDialog
        open={createDialogOpen}
        onOpenChange={setCreateDialogOpen}
        onSuccess={handleCreateSuccess}
      />
    </>
  );
}
