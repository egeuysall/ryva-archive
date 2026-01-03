import { PreferencesClient } from './preferences-client';
import type { Metadata } from 'next';

export const metadata: Metadata = {
  title: 'Preferences',
  description: 'Manage your notification and application preferences',
};

export default function PreferencesPage() {
  return <PreferencesClient />;
}
