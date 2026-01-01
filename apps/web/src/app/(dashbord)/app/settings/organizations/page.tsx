import { OrganizationsSettingsClient } from './organizations-settings-client';
import type { Metadata } from 'next';

export const metadata: Metadata = {
  title: 'Organization Settings',
  description: 'Manage your organization settings and team members',
};

export default function OrganizationsSettingsPage() {
  return <OrganizationsSettingsClient />;
}
