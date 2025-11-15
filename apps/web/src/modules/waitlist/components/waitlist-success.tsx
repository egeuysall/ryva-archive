'use client';

interface WaitlistSuccessProps {
  message?: string;
  position?: number | null;
  email: string;
  hasJoined: boolean;
  onReset: () => void;
}

export function WaitlistSuccess({
  message,
  position,
  email,
  hasJoined,
  onReset,
}: WaitlistSuccessProps) {
  return (
    <div>
      <h3>You&apos;re on the list!</h3>
      <p>{message || 'Successfully joined the waitlist!'}</p>
      {position && (
        <div>
          <p>Your position:</p>
          <p>#{position}</p>
        </div>
      )}
      <p>
        We&apos;ll notify you at <span>{email}</span> when we&apos;re ready!
      </p>
      {hasJoined && <button onClick={onReset}>Join with a different email</button>}
    </div>
  );
}
