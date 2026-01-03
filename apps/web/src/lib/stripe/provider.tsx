'use client';

import { Elements } from '@stripe/react-stripe-js';
import { loadStripe, type Stripe } from '@stripe/stripe-js';
import { useEffect, useState } from 'react';

interface StripeProviderProps {
  children: React.ReactNode;
}

// Initialize Stripe outside component to avoid recreating on every render
let stripePromise: Promise<Stripe | null> | null = null;

const getStripe = (): Promise<Stripe | null> => {
  if (!stripePromise) {
    const publishableKey = process.env.NEXT_PUBLIC_STRIPE_PUBLISHABLE_KEY;
    if (publishableKey) {
      stripePromise = loadStripe(publishableKey);
    }
  }
  return stripePromise || Promise.resolve(null);
};

export function StripeProvider({ children }: StripeProviderProps): React.ReactElement {
  const [stripe, setStripe] = useState<Stripe | null>(null);

  useEffect(() => {
    getStripe().then(setStripe);
  }, []);

  if (!stripe) {
    return <>{children}</>;
  }

  return <Elements stripe={stripe}>{children}</Elements>;
}
