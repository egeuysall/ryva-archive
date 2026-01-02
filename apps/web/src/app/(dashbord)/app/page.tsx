'use client';

import { useState } from 'react';
import { useOrganization } from '@/contexts/organization-context';
import { UpgradeDialog } from '@/modules/billing';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Button } from '@/components/ui/button';
import { ArrowRight, X, Sparkles, Users, Headphones } from 'lucide-react';

export default function AppPage() {
  const { activeOrganization } = useOrganization();
  const [upgradeDialogOpen, setUpgradeDialogOpen] = useState(false);
  const [ctaDismissed, setCtaDismissed] = useState(false);

  const currentPlan = activeOrganization?.organization_plan;
  const currentOrgId = activeOrganization?.organization_id;
  const isFreePlan = currentPlan === 'free';
  const showUpgradeCTA = isFreePlan && !ctaDismissed && currentOrgId;

  return (
    <div className="space-y-6">
      <div className="space-y-2">
        <h1>Dashboard</h1>
        <p className="text-muted-foreground">
          Welcome to Ryva. Your intelligent workspace is ready.
        </p>
      </div>

      {/* Upgrade CTA for Free Plan Users */}
      {showUpgradeCTA && (
        <Card className="relative overflow-hidden border-primary/50 `bg-linear-to-br from-primary/5 via-background to-background">
          <Button
            variant="ghost"
            size="icon-sm"
            className="absolute right-2 top-2 h-6 w-6"
            onClick={() => setCtaDismissed(true)}
          >
            <X className="h-4 w-4" />
          </Button>
          <CardHeader>
            <div className="flex items-center gap-2">
              <Sparkles className="h-5 w-5 text-primary" />
              <CardTitle className="text-xl">Unlock More Features</CardTitle>
            </div>
            <CardDescription className="text-base">
              Upgrade to a paid plan and supercharge your workspace
            </CardDescription>
          </CardHeader>
          <CardContent>
            <div className="space-y-4">
              <div className="grid gap-3 sm:grid-cols-3">
                <div className="flex items-start gap-3">
                  <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-primary/10">
                    <Sparkles className="h-4 w-4 text-primary" />
                  </div>
                  <div>
                    <p className="text-sm font-medium">More Storage</p>
                    <p className="text-xs text-muted-foreground">Up to 100GB for your projects</p>
                  </div>
                </div>
                <div className="flex items-start gap-3">
                  <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-primary/10">
                    <Users className="h-4 w-4 text-primary" />
                  </div>
                  <div>
                    <p className="text-sm font-medium">Team Collaboration</p>
                    <p className="text-xs text-muted-foreground">Work together seamlessly</p>
                  </div>
                </div>
                <div className="flex items-start gap-3">
                  <div className="flex h-8 w-8 shrink-0 items-center justify-center rounded-lg bg-primary/10">
                    <Headphones className="h-4 w-4 text-primary" />
                  </div>
                  <div>
                    <p className="text-sm font-medium">Priority Support</p>
                    <p className="text-xs text-muted-foreground">Get help when you need it</p>
                  </div>
                </div>
              </div>
              <Button
                onClick={() => setUpgradeDialogOpen(true)}
                size="lg"
                className="w-full sm:w-auto"
              >
                Upgrade Now
                <ArrowRight className="ml-2 h-4 w-4" />
              </Button>
            </div>
          </CardContent>
        </Card>
      )}

      <div className="grid gap-4 md:grid-cols-2 lg:grid-cols-3">
        <Card>
          <CardHeader>
            <CardTitle className="text-base">Projects</CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-2xl font-bold">0</p>
            <p className="text-sm text-muted-foreground">No projects yet</p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-base">Tasks</CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-2xl font-bold">0</p>
            <p className="text-sm text-muted-foreground">No tasks yet</p>
          </CardContent>
        </Card>

        <Card>
          <CardHeader>
            <CardTitle className="text-base">Focus Time</CardTitle>
          </CardHeader>
          <CardContent>
            <p className="text-2xl font-bold">0h</p>
            <p className="text-sm text-muted-foreground">Start tracking</p>
          </CardContent>
        </Card>
      </div>

      <Card>
        <CardHeader>
          <CardTitle>Getting Started</CardTitle>
          <CardDescription>Complete these steps to get the most out of Ryva</CardDescription>
        </CardHeader>
        <CardContent>
          <div className="space-y-3">
            <div className="flex items-center gap-3 text-sm">
              <div className="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-primary/10 text-primary">
                ✓
              </div>
              <span>Account created</span>
            </div>
            <div className="flex items-center gap-3 text-sm">
              <div className="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-primary/10 text-primary">
                ✓
              </div>
              <span>Onboarding completed</span>
            </div>
            <div className="flex items-center gap-3 text-sm text-muted-foreground">
              <div className="flex h-6 w-6 shrink-0 items-center justify-center rounded-full border"></div>
              <span>Create your first project</span>
            </div>
          </div>
        </CardContent>
      </Card>

      {/* Upgrade Dialog */}
      {currentOrgId && (
        <UpgradeDialog
          organizationId={currentOrgId}
          currentPlan={currentPlan as 'free' | 'personal' | 'team' | 'enterprise'}
          open={upgradeDialogOpen}
          onOpenChange={setUpgradeDialogOpen}
        />
      )}
    </div>
  );
}
