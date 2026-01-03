'use client';

import { useState, useEffect } from 'react';
import { usePreferences, useUpdatePreferences } from '@/modules/auth/hooks/use-auth-api';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Label } from '@/components/ui/label';
import { Switch } from '@/components/ui/switch';
import { Separator } from '@/components/ui/separator';
import { Skeleton } from '@/components/ui/skeleton';
import { toast } from 'sonner';

// Type-safe preferences structure matching backend expectations
interface NotificationPreferences {
  email_billing: boolean;
  email_team_activity: boolean;
  email_product_updates: boolean;
  email_marketing: boolean;
}

interface UserPreferences {
  notifications?: Partial<NotificationPreferences>;
  [key: string]: unknown;
}

// Default preferences
const defaultNotifications: NotificationPreferences = {
  email_billing: true,
  email_team_activity: true,
  email_product_updates: true,
  email_marketing: false,
};

export function PreferencesClient() {
  const { data: preferencesData, isLoading } = usePreferences();
  const updatePreferences = useUpdatePreferences();

  const [notifications, setNotifications] = useState<NotificationPreferences>(defaultNotifications);
  const [isSaving, setIsSaving] = useState(false);

  // Initialize state from preferences data
  useEffect(() => {
    if (preferencesData?.preferences) {
      const prefs = preferencesData.preferences as UserPreferences;
      if (prefs.notifications) {
        setNotifications({ ...defaultNotifications, ...prefs.notifications });
      }
    }
  }, [preferencesData]);

  // Save preferences
  const savePreferences = async (updatedNotifications: NotificationPreferences) => {
    setIsSaving(true);
    try {
      // Create a clean preferences object by merging existing with updated
      const currentPrefs = preferencesData?.preferences || {};

      // Deep clone to avoid circular references and ensure clean JSON
      const cleanPrefs: Record<string, unknown> = {};

      // Copy existing preferences (excluding notifications which we'll replace)
      for (const key in currentPrefs) {
        if (key !== 'notifications') {
          cleanPrefs[key] = currentPrefs[key];
        }
      }

      // Add updated notifications
      cleanPrefs.notifications = {
        email_billing: updatedNotifications.email_billing,
        email_team_activity: updatedNotifications.email_team_activity,
        email_product_updates: updatedNotifications.email_product_updates,
        email_marketing: updatedNotifications.email_marketing,
      };

      await updatePreferences.mutateAsync({
        preferences: cleanPrefs,
      });
      toast.success('Preferences saved');
    } catch (error) {
      toast.error(error instanceof Error ? error.message : 'Failed to save preferences');
    } finally {
      setIsSaving(false);
    }
  };

  // Update notification preference
  const updateNotificationPref = <K extends keyof NotificationPreferences>(
    key: K,
    value: NotificationPreferences[K]
  ) => {
    const updated = { ...notifications, [key]: value };
    setNotifications(updated);
    savePreferences(updated);
  };

  if (isLoading) {
    return (
      <div className="space-y-6">
        <div className="space-y-2">
          <Skeleton className="h-8 w-48" />
          <Skeleton className="h-4 w-96" />
        </div>
        <Skeleton className="h-[600px] w-full" />
      </div>
    );
  }

  return (
    <div className="space-y-6">
      <div className="space-y-2">
        <h1 className="text-3xl font-bold">Preferences</h1>
        <p className="text-muted-foreground">
          Manage your notification preferences and email settings
        </p>
      </div>

      <div className="space-y-6">
        {/* Notifications Section */}
        <Card>
          <CardHeader>
            <CardTitle>Email Notifications</CardTitle>
            <CardDescription>
              Choose what notifications you want to receive and how often. These settings control
              which emails we send you.
            </CardDescription>
          </CardHeader>
          <CardContent className="space-y-6">
            {/* Email Notification Types */}
            <div className="space-y-4">
              <div className="space-y-4">
                <Separator />
                <div className="flex items-center justify-between">
                  <div className="space-y-0.5 flex-1 pr-4">
                    <Label htmlFor="email-billing" className="font-medium">
                      Billing notifications
                    </Label>
                    <p className="text-sm text-muted-foreground">
                      Invoices, payment receipts, failed payments, and subscription changes
                    </p>
                  </div>
                  <Switch
                    id="email-billing"
                    checked={notifications.email_billing}
                    onCheckedChange={checked => updateNotificationPref('email_billing', checked)}
                    disabled={isSaving}
                  />
                </div>

                <Separator />

                <div className="flex items-center justify-between">
                  <div className="space-y-0.5 flex-1 pr-4">
                    <Label htmlFor="email-team" className="font-medium">
                      Team activity
                    </Label>
                    <p className="text-sm text-muted-foreground">
                      New team members, role changes, and organization invitations
                    </p>
                  </div>
                  <Switch
                    id="email-team"
                    checked={notifications.email_team_activity}
                    onCheckedChange={checked =>
                      updateNotificationPref('email_team_activity', checked)
                    }
                    disabled={isSaving}
                  />
                </div>

                <Separator />

                <div className="flex items-center justify-between">
                  <div className="space-y-0.5 flex-1 pr-4">
                    <Label htmlFor="email-product" className="font-medium">
                      Product updates
                    </Label>
                    <p className="text-sm text-muted-foreground">
                      New features, improvements, changelog, and important announcements
                    </p>
                  </div>
                  <Switch
                    id="email-product"
                    checked={notifications.email_product_updates}
                    onCheckedChange={checked =>
                      updateNotificationPref('email_product_updates', checked)
                    }
                    disabled={isSaving}
                  />
                </div>

                <Separator />

                <div className="flex items-center justify-between">
                  <div className="space-y-0.5 flex-1 pr-4">
                    <Label htmlFor="email-marketing" className="font-medium">
                      Marketing emails
                    </Label>
                    <p className="text-sm text-muted-foreground">
                      Tips, tutorials, best practices, and special offers
                    </p>
                  </div>
                  <Switch
                    id="email-marketing"
                    checked={notifications.email_marketing}
                    onCheckedChange={checked => updateNotificationPref('email_marketing', checked)}
                    disabled={isSaving}
                  />
                </div>
              </div>
            </div>

            {/* Info notice */}
            <div className="p-4 rounded-lg bg-muted/50 border">
              <p className="text-sm text-muted-foreground">
                <span className="font-medium text-foreground">Note:</span> Critical emails like
                password resets, security alerts, and payment failures will always be sent
                regardless of these settings to keep your account secure.
              </p>
            </div>
          </CardContent>
        </Card>
      </div>
    </div>
  );
}
