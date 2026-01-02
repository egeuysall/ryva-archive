import { redirect } from 'next/navigation';
import { createClient } from '@/lib/supabase/server';
import { CheckoutClient } from './checkout-client';

interface CheckoutPageProps {
  searchParams: Promise<{
    organization_id?: string;
    plan?: string;
  }>;
}

export default async function CheckoutPage({ searchParams }: CheckoutPageProps) {
  const supabase = await createClient();
  const {
    data: { user },
  } = await supabase.auth.getUser();

  if (!user) {
    redirect('/login?redirect=/app/checkout');
  }

  const params = await searchParams;
  const organizationId = params.organization_id;
  const plan = params.plan as 'personal' | 'team' | undefined;

  if (!organizationId || !plan) {
    redirect('/app/settings/billing');
  }

  // Validate plan
  if (plan !== 'personal' && plan !== 'team') {
    redirect('/app/settings/billing');
  }

  return (
    <div className="container max-w-4xl py-8">
      <CheckoutClient organizationId={organizationId} plan={plan} />
    </div>
  );
}
