'use client';

import React from 'react';
import { useRouter } from 'next/navigation';
import { Check, AlertCircle } from 'lucide-react';
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogHeader,
  DialogTitle,
} from '@/components/ui/dialog';
import {
  Card,
  CardContent,
  CardDescription,
  CardFooter,
  CardHeader,
  CardTitle,
} from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { Alert, AlertDescription, AlertTitle } from '@/components/ui/alert';
import { cn } from '@/lib/utils';
import { useOrganization } from '@/contexts/organization-context';

interface UpgradeDialogProps {
  organizationId: string;
  currentPlan?: 'free' | 'personal' | 'team' | 'enterprise';
  open: boolean;
  onOpenChange: (open: boolean) => void;
}

type PlanType = 'personal' | 'team';

interface PlanDetails {
  name: string;
  price: string;
  description: string;
  features: string[];
  popular?: boolean;
}

const plans: Record<PlanType, PlanDetails> = {
  personal: {
    name: 'Personal',
    price: '$20',
    description: 'Perfect for individuals and small projects',
    features: [
      'Up to 5 projects',
      'Basic analytics',
      'Email support',
      'API access',
      '10GB storage',
    ],
  },
  team: {
    name: 'Team',
    price: '$30',
    description: 'Best for growing teams and businesses',
    features: [
      'Unlimited projects',
      'Advanced analytics',
      'Priority support',
      'Advanced API access',
      '100GB storage',
      'Team collaboration',
      'Custom integrations',
    ],
    popular: true,
  },
};

export function UpgradeDialog({
  organizationId,
  currentPlan = 'free',
  open,
  onOpenChange,
}: UpgradeDialogProps) {
  const router = useRouter();
  const { activeOrganization } = useOrganization();

  // Check if organization has a slug (required for paid plans)
  const hasSlug =
    activeOrganization?.organization_slug != null && activeOrganization.organization_slug !== '';
  const needsSlug = currentPlan === 'free' && !hasSlug;

  const handleSelectPlan = (plan: PlanType) => {
    if (needsSlug) {
      // Redirect to organization settings to set slug first
      router.push('/app/settings/organizations');
      onOpenChange(false);
      return;
    }

    // Navigate to embedded checkout page
    router.push(`/app/checkout?organization_id=${organizationId}&plan=${plan}`);
    onOpenChange(false);
  };

  const isPlanCurrent = (plan: PlanType) => {
    return currentPlan === plan;
  };

  const isPlanDowngrade = (plan: PlanType) => {
    const planHierarchy = { free: 0, personal: 1, team: 2, enterprise: 3 };
    return planHierarchy[plan] < planHierarchy[currentPlan];
  };

  return (
    <Dialog open={open} onOpenChange={onOpenChange}>
      <DialogContent className="max-w-4xl">
        <DialogHeader>
          <DialogTitle>Upgrade Your Plan</DialogTitle>
          <DialogDescription>
            Choose a plan that fits your needs. You can upgrade or downgrade at any time.
          </DialogDescription>
        </DialogHeader>

        {needsSlug && (
          <Alert variant="destructive">
            <AlertCircle className="h-4 w-4" />
            <AlertTitle>Organization Slug Required</AlertTitle>
            <AlertDescription>
              You need to set a unique slug for your organization before upgrading to a paid plan.
              This slug will be used for your custom domain (e.g., yourslug.ryva.dev).
              <div className="mt-2">
                <Button
                  variant="outline"
                  size="sm"
                  onClick={() => {
                    router.push('/app/settings/organizations');
                    onOpenChange(false);
                  }}
                >
                  Go to Organization Settings
                </Button>
              </div>
            </AlertDescription>
          </Alert>
        )}

        <div className="grid gap-6 md:grid-cols-2">
          {(Object.entries(plans) as [PlanType, PlanDetails][]).map(([planKey, plan]) => {
            const isCurrent = isPlanCurrent(planKey);
            const isDowngrade = isPlanDowngrade(planKey);

            return (
              <Card
                key={planKey}
                className={cn(
                  'relative flex flex-col',
                  plan.popular && 'border-primary shadow-lg',
                  isCurrent && 'opacity-60'
                )}
              >
                {plan.popular && (
                  <div className="absolute -top-3 left-1/2 -translate-x-1/2">
                    <span className="rounded-full bg-primary px-3 py-1 text-xs font-semibold text-primary-foreground">
                      Most Popular
                    </span>
                  </div>
                )}

                <CardHeader>
                  <CardTitle className="text-2xl">{plan.name}</CardTitle>
                  <CardDescription>{plan.description}</CardDescription>
                  <div className="mt-4">
                    <span className="text-4xl font-bold">{plan.price}</span>
                    <span className="text-muted-foreground">/month</span>
                  </div>
                </CardHeader>

                <CardContent className="flex-1">
                  <ul className="space-y-3">
                    {plan.features.map((feature, index) => (
                      <li key={index} className="flex items-start gap-2">
                        <Check className="mt-0.5 h-4 w-4 shrink-0 text-primary" />
                        <span className="text-sm">{feature}</span>
                      </li>
                    ))}
                  </ul>
                </CardContent>

                <CardFooter>
                  <Button
                    className="w-full"
                    variant={plan.popular ? 'default' : 'outline'}
                    onClick={() => handleSelectPlan(planKey)}
                    disabled={isCurrent || needsSlug}
                  >
                    {isCurrent
                      ? 'Current Plan'
                      : needsSlug
                        ? 'Set Slug First'
                        : isDowngrade
                          ? 'Downgrade'
                          : 'Select Plan'}
                  </Button>
                </CardFooter>
              </Card>
            );
          })}
        </div>

        <div className="rounded-lg bg-muted p-4 text-sm text-muted-foreground">
          <p>
            <strong>Note:</strong> You&apos;ll be taken to a secure checkout page to complete your
            payment. Your subscription will start immediately after successful payment.
          </p>
        </div>
      </DialogContent>
    </Dialog>
  );
}
