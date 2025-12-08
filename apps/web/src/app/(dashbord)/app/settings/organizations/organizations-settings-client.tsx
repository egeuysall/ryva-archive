'use client';

import { useState } from 'react';
import { useUser } from '@/modules/auth/hooks/use-auth-api';
import { useOrganization } from '@/contexts/organization-context';
import { useDeleteOrganization } from '@/modules/organizations/hooks/use-organization-api';
import { CreateOrganizationDialog } from '@/modules/organizations/components/create-organization-dialog';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Badge } from '@/components/ui/badge';
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from '@/components/ui/alert-dialog';
import { Building2, Plus, Trash2 } from 'lucide-react';
import { toast } from 'sonner';

export function OrganizationsSettingsClient() {
  const { data: user } = useUser();
  const { activeOrganization, setActiveOrganization } = useOrganization();
  const deleteOrganization = useDeleteOrganization();
  const [createDialogOpen, setCreateDialogOpen] = useState(false);
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [orgToDelete, setOrgToDelete] = useState<string | null>(null);

  const organizations = user?.organizations || [];

  const handleDeleteClick = (orgId: string) => {
    setOrgToDelete(orgId);
    setDeleteDialogOpen(true);
  };

  const handleDeleteConfirm = async () => {
    if (!orgToDelete) return;

    try {
      await deleteOrganization.mutateAsync(orgToDelete);
      toast.success('Organization deleted successfully');

      // If we deleted the active org, switch to another one
      if (activeOrganization?.organization_id === orgToDelete) {
        const remainingOrgs = organizations.filter(org => org.organization_id !== orgToDelete);
        if (remainingOrgs.length > 0) {
          setActiveOrganization(remainingOrgs[0]);
        } else {
          setActiveOrganization(null);
        }
      }

      setDeleteDialogOpen(false);
      setOrgToDelete(null);
    } catch (error) {
      const message = error instanceof Error ? error.message : 'Failed to delete organization';
      toast.error('Delete failed', { description: message });
    }
  };

  const getPlanBadgeVariant = (plan: string) => {
    switch (plan) {
      case 'enterprise':
        return 'default' as const;
      case 'team':
        return 'secondary' as const;
      case 'free':
        return 'outline' as const;
      default:
        return 'outline' as const;
    }
  };

  return (
    <>
      <div className="space-y-6">
        <div className="flex items-center justify-between">
          <div className="space-y-2">
            <h1 className="text-3xl font-bold">Organizations</h1>
            <p className="text-muted-foreground">Manage your organization memberships</p>
          </div>
          <Button onClick={() => setCreateDialogOpen(true)}>
            <Plus className="mr-2 h-4 w-4" />
            Create Organization
          </Button>
        </div>

        <div className="grid gap-4">
          {organizations.length === 0 ? (
            <Card>
              <CardContent className="flex flex-col items-center justify-center py-12">
                <Building2 className="h-12 w-12 text-muted-foreground mb-4" />
                <h3 className="text-lg font-semibold mb-2">No organizations yet</h3>
                <p className="text-sm text-muted-foreground text-center mb-4">
                  Create your first organization to get started
                </p>
                <Button onClick={() => setCreateDialogOpen(true)}>
                  <Plus className="mr-2 h-4 w-4" />
                  Create Organization
                </Button>
              </CardContent>
            </Card>
          ) : (
            organizations.map(org => {
              const isActive = activeOrganization?.organization_id === org.organization_id;
              const canDelete = org.role === 'owner';

              return (
                <Card key={org.organization_id}>
                  <CardHeader>
                    <div className="flex items-start justify-between">
                      <div className="flex items-start gap-4">
                        <div className="flex h-12 w-12 items-center justify-center rounded-lg border bg-muted">
                          <Building2 className="h-6 w-6" />
                        </div>
                        <div className="space-y-1">
                          <div className="flex items-center gap-2">
                            <CardTitle className="text-xl">{org.organization_name}</CardTitle>
                            {isActive && (
                              <Badge variant="secondary" className="text-xs">
                                Active
                              </Badge>
                            )}
                          </div>
                          <CardDescription className="flex items-center gap-4">
                            <span className="capitalize">{org.role}</span>
                            {org.organization_slug && (
                              <span className="text-xs">{org.organization_slug}.ryva.dev</span>
                            )}
                          </CardDescription>
                        </div>
                      </div>
                      <div className="flex items-center gap-2">
                        <Badge variant={getPlanBadgeVariant(org.organization_plan)}>
                          {org.organization_plan.charAt(0).toUpperCase() +
                            org.organization_plan.slice(1)}
                        </Badge>
                      </div>
                    </div>
                  </CardHeader>
                  <CardContent>
                    <div className="flex items-center justify-between">
                      <div className="text-sm text-muted-foreground">
                        Joined {new Date(org.joined_at).toLocaleDateString()}
                      </div>
                      <div className="flex gap-2">
                        {!isActive && (
                          <Button
                            variant="outline"
                            size="sm"
                            onClick={() => setActiveOrganization(org)}
                          >
                            Switch to this organization
                          </Button>
                        )}
                        {canDelete && (
                          <Button
                            variant="destructive"
                            size="sm"
                            onClick={() => handleDeleteClick(org.organization_id)}
                            disabled={deleteOrganization.isPending}
                          >
                            <Trash2 className="h-4 w-4" />
                          </Button>
                        )}
                      </div>
                    </div>
                  </CardContent>
                </Card>
              );
            })
          )}
        </div>

        {organizations.length > 0 && (
          <Card>
            <CardHeader>
              <CardTitle>Organization Limits</CardTitle>
              <CardDescription>Your current plan limitations</CardDescription>
            </CardHeader>
            <CardContent className="space-y-2">
              <span className="font-medium">
                {organizations.length} / 1 <span className="text-muted-foreground">(Free)</span>
              </span>
              <p className="text-sm text-muted-foreground">
                Upgrade to a paid plan to create more organizations and unlock additional features.
              </p>
            </CardContent>
          </Card>
        )}
      </div>

      <CreateOrganizationDialog
        open={createDialogOpen}
        onOpenChange={setCreateDialogOpen}
        onSuccess={() => {
          setCreateDialogOpen(false);
        }}
      />

      <AlertDialog open={deleteDialogOpen} onOpenChange={setDeleteDialogOpen}>
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Delete organization?</AlertDialogTitle>
            <AlertDialogDescription>
              This action cannot be undone. This will permanently delete the organization and all
              associated data.
            </AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>Cancel</AlertDialogCancel>
            <AlertDialogAction
              onClick={handleDeleteConfirm}
              className="bg-destructive text-destructive-foreground hover:bg-destructive/90"
            >
              Delete
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </>
  );
}
