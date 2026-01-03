'use client';

import { useState } from 'react';
import { useForm } from 'react-hook-form';
import { zodResolver } from '@hookform/resolvers/zod';
import { z } from 'zod';
import { useUser } from '@/modules/auth/hooks/use-auth-api';
import { useOrganization } from '@/contexts/organization-context';
import {
  useDeleteOrganization,
  useUpdateOrganization,
} from '@/modules/organizations/hooks/use-organization-api';
import { CreateOrganizationDialog } from '@/modules/organizations/components/create-organization-dialog';
import { InviteMemberDialog } from '@/modules/organizations/components/invite-member-dialog';
import { PendingInvitations } from '@/modules/organizations/components/pending-invitations';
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
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Building2, Plus, Trash2, Edit, Loader2, UserPlus } from 'lucide-react';
import { toast } from 'sonner';

const editOrganizationSchema = z.object({
  name: z.string().min(3).max(100),
});

type EditOrganizationFormData = z.infer<typeof editOrganizationSchema>;

export function OrganizationsSettingsClient() {
  const { data: user, isLoading, isFetching } = useUser();
  const { activeOrganization, setActiveOrganization } = useOrganization();
  const deleteOrganization = useDeleteOrganization();
  const updateOrganization = useUpdateOrganization();
  const [createDialogOpen, setCreateDialogOpen] = useState(false);
  const [deleteDialogOpen, setDeleteDialogOpen] = useState(false);
  const [editDialogOpen, setEditDialogOpen] = useState(false);
  const [inviteDialogOpen, setInviteDialogOpen] = useState(false);
  const [orgToDelete, setOrgToDelete] = useState<string | null>(null);
  const [orgToEdit, setOrgToEdit] = useState<{
    id: string;
    name: string;
    slug: string | null;
    plan: string;
  } | null>(null);
  const [selectedOrgForInvite, setSelectedOrgForInvite] = useState<{
    id: string;
    name: string;
  } | null>(null);

  const form = useForm<EditOrganizationFormData>({
    resolver: zodResolver(editOrganizationSchema),
    defaultValues: {
      name: '',
    },
  });

  const organizations = user?.organizations || [];

  const handleEditClick = (org: {
    organization_id: string;
    organization_name: string;
    organization_slug?: string | null;
    organization_plan: string;
  }) => {
    setOrgToEdit({
      id: org.organization_id,
      name: org.organization_name,
      slug: org.organization_slug ?? null,
      plan: org.organization_plan,
    });
    form.reset({
      name: org.organization_name,
    });
    setEditDialogOpen(true);
  };

  const handleEditSubmit = (data: EditOrganizationFormData) => {
    if (!orgToEdit || updateOrganization.isPending) return;

    updateOrganization.mutate(
      {
        organizationId: orgToEdit.id,
        data: {
          name: data.name,
        },
      },
      {
        onSuccess: () => {
          toast.success('Organization updated successfully');
          setEditDialogOpen(false);
          setOrgToEdit(null);
          form.reset();
        },
        onError: (error: unknown) => {
          // Extract error message from API response
          let message = 'Failed to update organization';
          if (error && typeof error === 'object' && 'error' in error) {
            const apiError = error as {
              error?: { message?: string; details?: Record<string, string> };
            };
            if (apiError.error?.message) {
              message = apiError.error.message;
            } else if (apiError.error?.details?.slug) {
              message = apiError.error.details.slug;
            }
          } else if (error instanceof Error) {
            message = error.message;
          }
          toast.error('Update failed', { description: message });
        },
      }
    );
  };

  const handleDeleteClick = (orgId: string) => {
    setOrgToDelete(orgId);
    setDeleteDialogOpen(true);
  };

  const handleDeleteConfirm = () => {
    if (!orgToDelete) return;

    const orgIdToDelete = orgToDelete;

    deleteOrganization.mutate(orgIdToDelete, {
      onSuccess: () => {
        toast.success('Organization deleted successfully');

        // If we deleted the active org, switch to another one
        if (activeOrganization?.organization_id === orgIdToDelete) {
          const remainingOrgs = organizations.filter(org => org.organization_id !== orgIdToDelete);
          if (remainingOrgs.length > 0) {
            setActiveOrganization(remainingOrgs[0]);
          } else {
            setActiveOrganization(null);
          }
        }

        setDeleteDialogOpen(false);
        setOrgToDelete(null);
      },
      onError: (error: unknown) => {
        const message = error instanceof Error ? error.message : 'Failed to delete organization';
        toast.error('Delete failed', { description: message });
      },
    });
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

  const handleInviteClick = (org: { organization_id: string; organization_name: string }) => {
    setSelectedOrgForInvite({
      id: org.organization_id,
      name: org.organization_name,
    });
    setInviteDialogOpen(true);
  };

  const canManageMembers = (role: string) => {
    return role === 'owner' || role === 'admin';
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
          {isLoading || isFetching ? (
            <Card>
              <CardContent className="flex flex-col items-center justify-center py-12">
                <Loader2 className="h-12 w-12 text-muted-foreground mb-4 animate-spin" />
                <h3 className="text-lg font-semibold mb-2">Loading organizations...</h3>
              </CardContent>
            </Card>
          ) : organizations.length === 0 ? (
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
                <div key={org.organization_id} className="space-y-4">
                  <Card>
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
                          {canManageMembers(org.role) && (
                            <Button
                              variant="outline"
                              size="sm"
                              onClick={() => handleInviteClick(org)}
                            >
                              <UserPlus className="h-4 w-4 mr-2" />
                              Invite Member
                            </Button>
                          )}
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
                            <>
                              {org.organization_plan !== 'free' && (
                                <Button
                                  variant="outline"
                                  size="sm"
                                  onClick={() => handleEditClick(org)}
                                >
                                  <Edit className="h-4 w-4" />
                                </Button>
                              )}
                              <Button
                                variant="destructive"
                                size="sm"
                                onClick={() => handleDeleteClick(org.organization_id)}
                                disabled={deleteOrganization.isPending}
                              >
                                <Trash2 className="h-4 w-4" />
                              </Button>
                            </>
                          )}
                        </div>
                      </div>
                    </CardContent>
                  </Card>

                  {canManageMembers(org.role) && (
                    <PendingInvitations
                      organizationId={org.organization_id}
                      organizationName={org.organization_name}
                    />
                  )}
                </div>
              );
            })
          )}
        </div>

        {organizations.length > 0 && (
          <Card>
            <CardHeader>
              <CardTitle>Organization Limits</CardTitle>
              <CardDescription>Your current organization limits</CardDescription>
            </CardHeader>
            <CardContent className="space-y-2">
              <span className="font-medium">
                {organizations.length} / 10{' '}
                <span className="text-muted-foreground">Organziations</span>
              </span>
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

      <Dialog open={editDialogOpen} onOpenChange={setEditDialogOpen}>
        <DialogContent className="sm:max-w-[500px]">
          <DialogHeader>
            <DialogTitle>Edit Organization</DialogTitle>
            <DialogDescription>
              Update your organization name. The subdomain is automatically generated and cannot be
              changed.
            </DialogDescription>
          </DialogHeader>

          <Form {...form}>
            <form onSubmit={form.handleSubmit(handleEditSubmit)} className="space-y-6">
              <FormField
                control={form.control}
                name="name"
                render={({ field }) => (
                  <FormItem>
                    <FormLabel>Organization Name</FormLabel>
                    <FormControl>
                      <Input
                        placeholder="Acme Inc."
                        {...field}
                        disabled={updateOrganization.isPending}
                        autoFocus
                      />
                    </FormControl>
                    <FormDescription>The display name for your organization.</FormDescription>
                    <FormMessage />
                  </FormItem>
                )}
              />

              {orgToEdit?.slug && (
                <div className="space-y-2">
                  <Label>Organization Subdomain</Label>
                  <Input value={`${orgToEdit.slug}.ryva.dev`} disabled></Input>
                  <p className="text-sm text-muted-foreground">
                    Your subdomain is automatically generated from your organization name and cannot
                    be changed.
                  </p>
                </div>
              )}

              <DialogFooter>
                <Button
                  type="button"
                  variant="outline"
                  onClick={() => {
                    if (updateOrganization.isPending) return;
                    setEditDialogOpen(false);
                    setOrgToEdit(null);
                    form.reset();
                  }}
                  disabled={updateOrganization.isPending}
                >
                  Cancel
                </Button>
                <Button
                  type="submit"
                  disabled={updateOrganization.isPending}
                  onClick={e => {
                    if (updateOrganization.isPending) {
                      e.preventDefault();
                      return;
                    }
                  }}
                >
                  {updateOrganization.isPending && (
                    <Loader2 className="mr-2 h-4 w-4 animate-spin" />
                  )}
                  Save Changes
                </Button>
              </DialogFooter>
            </form>
          </Form>
        </DialogContent>
      </Dialog>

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

      {selectedOrgForInvite && (
        <InviteMemberDialog
          open={inviteDialogOpen}
          onOpenChange={setInviteDialogOpen}
          organizationId={selectedOrgForInvite.id}
          organizationName={selectedOrgForInvite.name}
          onSuccess={() => {
            setInviteDialogOpen(false);
            setSelectedOrgForInvite(null);
          }}
        />
      )}
    </>
  );
}
