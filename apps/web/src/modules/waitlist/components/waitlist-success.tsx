'use client';

import { Button } from '@/components/ui/button';
import { Card, CardContent } from '@/components/ui/card';

interface WaitlistSuccessProps {
  position?: number | null;
  email: string;
  hasJoined: boolean;
  onReset: () => void;
}

export function WaitlistSuccess({ position, email, hasJoined, onReset }: WaitlistSuccessProps) {
  return (
    <Card>
      <CardContent className="pt-6 text-center space-y-6">
        <div className="space-y-2">
          <h3 className="text-2xl font-bold">You&apos;re in!</h3>
          <p className="text-muted-foreground">
            {position && (
              <>
                You&apos;re spot <span className="text-foreground font-semibold">#{position}</span>{' '}
                in line.{' '}
              </>
            )}
            We&apos;ll send exclusive updates to{' '}
            <span className="text-foreground font-medium">{email}</span> as we build something
            incredible.
          </p>
        </div>

        {hasJoined && (
          <Button onClick={onReset} variant="outline" className="w-full" size="lg">
            Use a different email
          </Button>
        )}
      </CardContent>
    </Card>
  );
}
