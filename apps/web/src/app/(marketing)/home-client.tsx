'use client';

import Link from 'next/link';
import { useJoinWaitlist } from '@/modules/waitlist';
import { useWaitlistStore } from '@/stores/waitlist';
import { WaitlistForm, WaitlistSuccess } from '@/modules/waitlist/components';
import { OptimizedImage } from '@/components/ui/optimized-image';
import { Avatar, AvatarFallback, AvatarImage } from '@/components/ui/avatar';
import { Badge } from '@/components/ui/badge';
import { LightRays } from '@/components/ui/light-rays';
import { GridPattern } from '@/components/ui/grid-pattern';
import { motion } from 'motion/react';
import { fadeInUpBlur, withDelay } from '@/lib/animations';
export function HomeClient() {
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
    <div className="relative min-h-screen w-full overflow-hidden flex flex-col">
      {/* Animated light rays background */}
      <LightRays
        count={8}
        color="oklch(0.2686 0 0 / 0.6)"
        blur={32}
        speed={4}
        length="80vh"
        className="-z-20"
      />

      {/* Static grid pattern background */}
      <GridPattern
        width={40}
        height={40}
        className="absolute inset-0 -z-10 stroke-muted fill-muted mask-[radial-gradient(350px_circle_at_center,white,transparent)] md:mask-[radial-gradient(450px_circle_at_center,white,transparent)] lg:mask-[radial-gradient(550px_circle_at_center,white,transparent)]"
      />

      <div className="relative w-full mx-auto max-w-md px-4 py-12 sm:py-16 md:py-20 flex-1 flex items-center">
        <motion.main className="space-y-8 w-full">
          <motion.div className="flex justify-center mb-6" {...fadeInUpBlur}>
            <OptimizedImage
              src="/images/brand/logo.svg"
              alt="Ryva logo"
              width={48}
              height={48}
              className="h-10 w-10"
              priority
            />
          </motion.div>

          <motion.div className="space-y-3 text-center mb-8" {...withDelay(fadeInUpBlur, 0.15)}>
            <Badge variant="outline" className="">
              Early Access &middot; Limited Spots
            </Badge>
            <h1>Stop Losing Focus. Start Building Faster.</h1>
            <p className="text-secondary-foreground">
              All your projects in one intelligent workspace. No tab chaos, no context switching.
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
              {[1, 2, 3, 4, 5].map(i => (
                <Avatar key={i} className="ring-2 ring-background">
                  <AvatarImage src={`/avatars/avatar-${i}.png`} alt={`User ${i}`} />
                  <AvatarFallback>U{i}</AvatarFallback>
                </Avatar>
              ))}
            </div>
            <p className="text-center text-sm text-secondary-foreground">
              Join <span className="text-foreground font-semibold">500+</span> developers already
              waiting
            </p>
          </motion.div>
        </motion.main>
      </div>

      <motion.footer className="pb-6 space-y-2" {...withDelay(fadeInUpBlur, 0.6)}>
        <div className="flex items-center justify-center gap-2 text-center text-sm text-muted-foreground">
          <Link href="/blog" className="text-primary hover:text-primary/80 transition-colors">
            Blog
          </Link>
          <span>&middot;</span>
          <Link href="/privacy" className="text-primary hover:text-primary/80 transition-colors">
            Privacy
          </Link>
          <span>&middot;</span>
          <Link href="/terms" className="text-primary hover:text-primary/80 transition-colors">
            Terms
          </Link>
          <span>&middot;</span>
          <Link
            href="https://status.ryva.dev"
            className="text-primary hover:text-primary/80 transition-colors"
          >
            Status
          </Link>
        </div>
        <p className="text-center text-sm text-muted-foreground">
          &copy; {new Date().getFullYear()} Ryva. All rights reserved.
        </p>
      </motion.footer>
    </div>
  );
}
