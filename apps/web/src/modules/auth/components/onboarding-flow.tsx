'use client';

import { useState } from 'react';
import { useRouter } from 'next/navigation';
import { useCompleteOnboarding, useUpdateProfile } from '../hooks/use-auth-api';
import { Button } from '@/components/ui/button';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { toast } from 'sonner';
import { motion } from 'motion/react';
import { fadeInUpBlur, withDelay } from '@/lib/animations';

interface OnboardingFlowProps {
  initialName?: string | null;
  userEmail?: string;
}

export function OnboardingFlow({ initialName, userEmail }: OnboardingFlowProps) {
  const router = useRouter();
  const [step, setStep] = useState(1);
  const [fullName, setFullName] = useState(initialName || '');
  const updateProfile = useUpdateProfile();
  const completeOnboarding = useCompleteOnboarding();

  const [isCompleting, setIsCompleting] = useState(false);

  async function handleComplete() {
    setIsCompleting(true);

    try {
      // Update profile if name was changed
      if (fullName && fullName !== initialName) {
        await updateProfile.mutateAsync({ full_name: fullName });
      }

      // Mark onboarding as complete
      await completeOnboarding.mutateAsync();

      toast.success('Welcome to Ryva!');
      router.push('/app');
      router.refresh();
    } catch (error) {
      // If onboarding is already completed, just redirect to app
      const errorMessage = error instanceof Error ? error.message : 'Failed to complete onboarding';
      if (errorMessage.toLowerCase().includes('already completed')) {
        toast.success('Welcome to Ryva!');
        router.push('/app');
        router.refresh();
        return;
      }

      toast.error(errorMessage);
      setIsCompleting(false);
    }
  }

  if (step === 1) {
    return (
      <div className="space-y-8 w-full">
        <motion.div className="space-y-3 text-center" {...fadeInUpBlur}>
          <h1>Welcome to Ryva</h1>
          <p className="text-secondary-foreground">
            Your intelligent workspace where focus meets productivity
          </p>
        </motion.div>

        <motion.div className="space-y-6" {...withDelay(fadeInUpBlur, 0.15)}>
          <div className="space-y-4 text-sm text-secondary-foreground">
            <div className="flex items-start gap-3">
              <div className="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-primary/10 text-primary">
                1
              </div>
              <div>
                <p className="font-medium text-foreground">All projects in one place</p>
                <p className="text-xs">No more tab chaos or context switching</p>
              </div>
            </div>

            <div className="flex items-start gap-3">
              <div className="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-primary/10 text-primary">
                2
              </div>
              <div>
                <p className="font-medium text-foreground">Stay focused</p>
                <p className="text-xs">Intelligent workspace management for developers</p>
              </div>
            </div>

            <div className="flex items-start gap-3">
              <div className="flex h-6 w-6 shrink-0 items-center justify-center rounded-full bg-primary/10 text-primary">
                3
              </div>
              <div>
                <p className="font-medium text-foreground">Build faster</p>
                <p className="text-xs">Everything you need, nothing you don&apos;t</p>
              </div>
            </div>
          </div>

          <Button onClick={() => setStep(2)} className="w-full">
            Continue
          </Button>
        </motion.div>
      </div>
    );
  }

  if (step === 2) {
    return (
      <div className="space-y-8 w-full">
        <motion.div className="space-y-3 text-center" {...fadeInUpBlur}>
          <h1>Let&apos;s get you set up</h1>
          <p className="text-secondary-foreground">Help us personalize your experience</p>
        </motion.div>

        <motion.div className="space-y-6" {...withDelay(fadeInUpBlur, 0.15)}>
          <div className="space-y-4">
            <div className="space-y-2">
              <Label htmlFor="email">Email</Label>
              <Input id="email" type="email" value={userEmail || ''} disabled />
            </div>

            <div className="space-y-2">
              <Label htmlFor="full_name">Full name</Label>
              <Input
                id="full_name"
                type="text"
                placeholder="John Doe"
                value={fullName}
                onChange={e => setFullName(e.target.value)}
                disabled={isCompleting}
              />
              <p className="text-xs text-muted-foreground">
                This will be displayed in your profile
              </p>
            </div>
          </div>

          <div className="flex gap-3">
            <Button
              variant="outline"
              onClick={() => setStep(1)}
              disabled={isCompleting}
              className="w-full"
            >
              Back
            </Button>
            <Button onClick={handleComplete} disabled={isCompleting} className="w-full">
              {isCompleting ? 'Setting up...' : 'Complete setup'}
            </Button>
          </div>
        </motion.div>
      </div>
    );
  }

  return null;
}
