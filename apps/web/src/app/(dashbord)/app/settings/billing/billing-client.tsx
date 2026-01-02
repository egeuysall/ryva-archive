'use client';

import { useEffect, useState } from 'react';
import { useQueryClient } from '@tanstack/react-query';
import { useUser, authKeys } from '@/modules/auth/hooks/use-auth-api';
import { useOrganization } from '@/contexts/organization-context';
import {
  useSubscriptionStatus,
  useCreateBillingPortalSession,
  UpgradeDialog,
} from '@/modules/billing';
import { Badge } from '@/components/ui/badge';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select';
import { Skeleton } from '@/components/ui/skeleton';
import { Separator } from '@/components/ui/separator';
import { Label } from '@/components/ui/label';
import { ExternalLink, CreditCard, Calendar, AlertCircle } from 'lucide-react';
import { toast } from 'sonner';

export function BillingClient() {
  const queryClient = useQueryClient();
  const { data: user } = useUser();
  const { activeOrganization, setActiveOrganization } = useOrganization();
  const [upgradeDialogOpen, setUpgradeDialogOpen] = useState(false);
  const { mutate: openBillingPortal, isPending: isOpeningPortal } = useCreateBillingPortalSession();

  // Check if user has permission to manage billing (only owners and admins)
  const canManageBilling =
    activeOrganization?.role === 'owner' || activeOrganization?.role === 'admin';

  // Force cache refresh on mount to ensure fresh data after payment
  useEffect(() => {
    queryClient.invalidateQueries({ queryKey: authKeys.me });
  }, [queryClient]);

  // Debug log in development
  useEffect(() => {
    if (process.env.NODE_ENV === 'development') {
      console.log('[Billing Debug] User data:', user);
      console.log('[Billing Debug] Active org:', activeOrganization);
    }
  }, [user, activeOrganization]);

  const organizations = user?.organizations || [];
  const currentOrgId = activeOrganization?.organization_id;
  const currentPlan = activeOrganization?.organization_plan as
    | 'free'
    | 'personal'
    | 'team'
    | 'enterprise'
    | undefined;

  // Fetch subscription status for current organization
  const { data: subscription, isLoading: isLoadingSubscription } =
    useSubscriptionStatus(currentOrgId);

  const handleOrganizationChange = (orgId: string) => {
    const selectedOrg = organizations.find(org => org.organization_id === orgId);
    if (selectedOrg) {
      setActiveOrganization(selectedOrg);
    }
  };

  const handleManageBilling = () => {
    if (!currentOrgId) {
      toast.error('No organization selected');
      return;
    }

    openBillingPortal({ organizationId: currentOrgId });
  };

  const handleUpgrade = () => {
    setUpgradeDialogOpen(true);
  };

  const formatDate = (dateString: string) => {
    try {
      return new Date(dateString).toLocaleDateString('en-US', {
        year: 'numeric',
        month: 'long',
        day: 'numeric',
      });
    } catch {
      return dateString;
    }
  };

  const getStatusVariant = (
    status: string
  ): 'default' | 'secondary' | 'destructive' | 'outline' => {
    switch (status) {
      case 'active':
      case 'trialing':
        return 'default'; // Primary/success state
      case 'past_due':
        return 'destructive'; // Error state
      case 'canceled':
        return 'secondary'; // Muted state
      default:
        return 'secondary'; // Fallback to muted
    }
  };

  const getStatusText = (status: string) => {
    switch (status) {
      case 'active':
        return 'Active';
      case 'past_due':
        return 'Past Due';
      case 'canceled':
        return 'Canceled';
      case 'trialing':
        return 'Trialing';
      default:
        return status.charAt(0).toUpperCase() + status.slice(1);
    }
  };

  const isPaidPlan = currentPlan && currentPlan !== 'free';

  // Show permission denied message for members
  if (!canManageBilling) {
    return (
      <div className="space-y-6">
        <div className="space-y-2">
          <h1 className="text-3xl font-bold">Billing</h1>
          <p className="text-muted-foreground">Manage your subscription and billing settings</p>
        </div>

        <Card>
          <CardContent className="pt-6">
            <div className="flex flex-col items-center justify-center py-12 text-center">
              <h3 className="text-lg font-semibold mb-2">Access Restricted</h3>
              <p className="text-sm text-muted-foreground max-w-sm">
                Only organization owners and admins can manage billing settings. Please contact an
                owner or admin if you need to make changes.
              </p>
            </div>
          </CardContent>
        </Card>
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div className="space-y-2">
        <h1 className="text-3xl font-bold">Billing</h1>
        <p className="text-muted-foreground">Manage your subscription and billing settings</p>
      </div>

      <div className="space-y-6">
        {/* Organization Selector */}
        {organizations.length > 1 && (
          <Card>
            <CardHeader>
              <CardTitle>Organization</CardTitle>
              <CardDescription>Select an organization to manage billing</CardDescription>
            </CardHeader>
            <CardContent>
              <div className="flex items-center gap-6">
                <div className="flex-1">
                  <Label className="text-sm font-medium">Active Organization</Label>
                </div>
                <div className="flex-1">
                  <Select value={currentOrgId || ''} onValueChange={handleOrganizationChange}>
                    <SelectTrigger>
                      <SelectValue placeholder="Select organization" />
                    </SelectTrigger>
                    <SelectContent>
                      {organizations.map(org => (
                        <SelectItem key={org.organization_id} value={org.organization_id}>
                          {org.organization_name}
                        </SelectItem>
                      ))}
                    </SelectContent>
                  </Select>
                </div>
              </div>
            </CardContent>
          </Card>
        )}

        {/* Current Plan */}
        <Card>
          <CardHeader>
            <CardTitle>Current Plan</CardTitle>
            <CardDescription>
              {currentPlan === 'free'
                ? 'Upgrade to unlock more features'
                : 'Your subscription details'}
            </CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-6">
              {/* Plan Badge */}
              <div className="flex items-center gap-6">
                <div className="flex-1">
                  <Label className="text-sm font-medium">Plan</Label>
                </div>
                <div className="flex-1">
                  {currentPlan ? (
                    <Badge variant={currentPlan === 'team' ? 'default' : 'outline'}>
                      {currentPlan.charAt(0).toUpperCase() + currentPlan.slice(1)}
                    </Badge>
                  ) : (
                    <Skeleton className="h-6 w-20" />
                  )}
                </div>
              </div>

              {/* Subscription Status - Only show for paid plans */}
              {isPaidPlan && (
                <>
                  <Separator />

                  {isLoadingSubscription ? (
                    <div className="space-y-4">
                      <Skeleton className="h-6 w-full" />
                      <Skeleton className="h-6 w-full" />
                      <Skeleton className="h-6 w-full" />
                    </div>
                  ) : subscription ? (
                    <>
                      {/* Status */}
                      <div className="flex items-center gap-6">
                        <div className="flex-1">
                          <Label className="text-sm font-medium">Status</Label>
                        </div>
                        <div className="flex-1">
                          <Badge variant={getStatusVariant(subscription.status)}>
                            {getStatusText(subscription.status)}
                          </Badge>
                        </div>
                      </div>

                      <Separator />

                      {/* Next Billing Date */}
                      {subscription.current_period_end && (
                        <>
                          <div className="flex items-center gap-6">
                            <div className="flex-1">
                              <Label className="text-sm font-medium">
                                {subscription.cancel_at_period_end
                                  ? 'Expires On'
                                  : 'Next Billing Date'}
                              </Label>
                            </div>
                            <div className="flex-1 flex items-center gap-2">
                              <Calendar className="h-4 w-4 text-muted-foreground" />
                              <span className="text-sm">
                                {formatDate(subscription.current_period_end)}
                              </span>
                            </div>
                          </div>
                        </>
                      )}

                      {/* Cancellation Notice */}
                      {subscription.cancel_at_period_end && (
                        <>
                          <div className="rounded-lg bg-orange-50 p-4 dark:bg-orange-950/20">
                            <div className="flex gap-3">
                              <AlertCircle className="h-5 w-5 shrink-0 text-orange-600 dark:text-orange-400" />
                              <div className="space-y-1">
                                <p className="text-sm font-medium text-orange-900 dark:text-orange-100">
                                  Subscription Ending
                                </p>
                                <p className="text-sm text-orange-800 dark:text-orange-200">
                                  Your subscription will be canceled at the end of the current
                                  billing period. You can reactivate it anytime from the billing
                                  portal.
                                </p>
                              </div>
                            </div>
                          </div>
                        </>
                      )}
                    </>
                  ) : (
                    <div className="rounded-lg bg-muted p-4">
                      <p className="text-sm text-muted-foreground">
                        No active subscription found. This might be because the subscription is
                        still being processed.
                      </p>
                    </div>
                  )}
                </>
              )}

              {/* Free Plan Message */}
              {currentPlan === 'free' && (
                <>
                  <Separator />
                  <div className="rounded-lg bg-muted p-4">
                    <p className="text-sm text-muted-foreground">
                      You&apos;re currently on the free plan. Upgrade to unlock advanced features,
                      more storage, and priority support.
                    </p>
                  </div>
                </>
              )}
            </div>
          </CardContent>
        </Card>

        {/* Actions */}
        <Card>
          <CardHeader>
            <CardTitle>Actions</CardTitle>
            <CardDescription>Manage your subscription and billing information</CardDescription>
          </CardHeader>
          <CardContent>
            <div className="flex flex-col gap-3 sm:flex-row">
              <Button onClick={handleUpgrade} size="lg" className="flex-1" disabled={!currentOrgId}>
                <CreditCard className="mr-2 h-4 w-4" />
                {currentPlan === 'free' ? 'Upgrade Plan' : 'Change Plan'}
              </Button>

              {isPaidPlan && (
                <Button
                  onClick={handleManageBilling}
                  variant="outline"
                  size="lg"
                  className="flex-1"
                  disabled={!currentOrgId || isOpeningPortal}
                >
                  {isOpeningPortal ? (
                    'Opening...'
                  ) : (
                    <>
                      <ExternalLink className="mr-2 h-4 w-4" />
                      Manage Billing
                    </>
                  )}
                </Button>
              )}
            </div>
            <p className="mt-4 text-xs text-muted-foreground">
              {isPaidPlan
                ? 'Use the billing portal to update payment methods, view invoices, and manage your subscription.'
                : 'Click upgrade to choose a plan that fits your needs.'}
            </p>
          </CardContent>
        </Card>
      </div>

      {/* Upgrade Dialog */}
      {currentOrgId && (
        <UpgradeDialog
          organizationId={currentOrgId}
          currentPlan={currentPlan}
          open={upgradeDialogOpen}
          onOpenChange={setUpgradeDialogOpen}
        />
      )}
    </div>
  );
}
