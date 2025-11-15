'use client';

import { useJoinWaitlist } from '@/modules/waitlist';
import { useWaitlistStore } from '@/stores/waitlist';
import { WaitlistForm, WaitlistSuccess } from '@/modules/waitlist/components';

export default function HomePage() {
  const { mutate, isPending, isSuccess, error, data } = useJoinWaitlist();
  const { hasJoined, email: savedEmail, position: savedPosition, reset } = useWaitlistStore();

  const showSuccess = isSuccess || hasJoined;
  const displayPosition = data?.position || savedPosition;
  const displayEmail = savedEmail || '';

  const handleSubmit = (formData: { email: string; name?: string }) => {
    mutate({ email: formData.email, name: formData.name });
  };

  return (
    <main>
      <div>
        <h1>Welcome to Ryva</h1>
        <p>The modern SaaS platform built for speed, security, and scale</p>

        {!showSuccess ? (
          <WaitlistForm onSubmit={handleSubmit} isPending={isPending} error={error} />
        ) : (
          <WaitlistSuccess
            message={data?.message}
            position={displayPosition}
            email={displayEmail}
            hasJoined={hasJoined}
            onReset={reset}
          />
        )}
      </div>
    </main>
  );
}
