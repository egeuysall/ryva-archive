'use client';

import { useJoinWaitlist } from '@/modules/waitlist';
import { useWaitlistStore } from '@/stores/waitlist';
import { WaitlistForm, WaitlistSuccess } from '@/modules/waitlist/components';
import { OptimizedImage } from '@/components/ui/optimized-image';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import { motion } from 'framer-motion';
import { fadeInUpBlur, withDelay } from '@/lib/animations';

export default function HomePage() {
  const { mutate, isPending, isSuccess, error, data, reset: resetMutation } = useJoinWaitlist();
  const { hasJoined, email: savedEmail, position: savedPosition, reset } = useWaitlistStore();

  const showSuccess = isSuccess || hasJoined;
  const displayPosition = data?.position || savedPosition;
  const displayEmail = savedEmail || '';

  const handleSubmit = (formData: { email: string; name?: string }) => {
    mutate({ email: formData.email, name: formData.name });
  };

  const handleReset = () => {
    reset();
    resetMutation();
  };

  return (
    <div className="w-full mx-auto max-w-md px-4 py-12 sm:py-16 md:py-20">
      <motion.main className="space-y-8">
        <motion.div className="flex justify-center mb-6" {...fadeInUpBlur}>
          <OptimizedImage
            src="/images/brand/logo.svg"
            alt="Ryva logo"
            width={72}
            height={72}
            priority
          />
        </motion.div>

        <motion.div className="space-y-3 text-center mb-8" {...withDelay(fadeInUpBlur, 0.15)}>
          <Badge variant="outline" className="">
            Ryva v1 &middot; Coming Soon
          </Badge>
          <h1>Join the Waitlist for Ryva</h1>
          <p className="text-secondary-foreground">
            Your Projects. One Workspace. Zero Context Switching.
          </p>
        </motion.div>

        <motion.div {...withDelay(fadeInUpBlur, 0.3)}>
          {!showSuccess ? (
            <WaitlistForm onSubmit={handleSubmit} isPending={isPending} error={error} />
          ) : (
            <WaitlistSuccess
              position={displayPosition}
              email={displayEmail}
              hasJoined={hasJoined}
              onReset={handleReset}
            />
          )}
        </motion.div>

        <motion.div className="mt-8 space-y-4" {...withDelay(fadeInUpBlur, 0.45)}>
          <div className="flex justify-center -space-x-3">
            {[1, 2, 3].map(i => (
              <Avatar key={i} className="ring-2 ring-background">
                <AvatarImage src={`/avatars/avatar-${i}.png`} alt={`User ${i}`} />
                <AvatarFallback>U{i}</AvatarFallback>
              </Avatar>
            ))}
          </div>
          <p className="text-center text-sm text-secondary-foreground">
            Join <span className="text-foreground">500+</span> people on the waitlist
          </p>
        </motion.div>
      </motion.main>
    </div>
  );
}
