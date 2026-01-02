import { BillingClient } from './billing-client';
import type { Metadata } from 'next';

export const metadata: Metadata = {
  title: 'Billing Settings',
  description: 'Manage your subscription and billing settings',
};

export default function BillingPage() {
  return <BillingClient />;
}
