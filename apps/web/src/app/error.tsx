'use client';

import { useEffect } from 'react';
import { Button } from '@/components/ui/button';

export default function Error({
  error,
  reset,
}: {
  error: Error & { digest?: string };
  reset: () => void;
}) {
  useEffect(() => {
    // Log to error monitoring service (Sentry is already configured)
    if (process.env.NODE_ENV === 'development') {
      console.error(error);
    }
  }, [error]);

  return (
    <div className="flex min-h-screen flex-col items-center justify-center text-center gap-4">
      <h2>Something went wrong!</h2>
      <p className="text-secondary-foreground">An error occurred while processing your request.</p>
      <Button onClick={reset}>Try again</Button>
    </div>
  );
}
