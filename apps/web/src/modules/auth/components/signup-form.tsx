'use client';

import { useState, useRef } from 'react';
import React from 'react';
import { createClient } from '@/lib/supabase/client';
import { cn } from '@/lib/utils';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Field, FieldDescription, FieldGroup, FieldLabel } from '@/components/ui/field';
import { Input } from '@/components/ui/input';
import { toast } from 'sonner';
import Link from 'next/link';
import { FaGoogle, FaGithub } from 'react-icons/fa';
import type { OAuthProvider } from '@/modules/auth/types';
import HCaptcha from '@hcaptcha/react-hcaptcha';

export function SignupForm({ className, ...props }: React.ComponentProps<'div'>) {
  const [loading, setLoading] = useState(false);
  const [oAuthLoading, setOAuthLoading] = useState<OAuthProvider | null>(null);
  const [captchaToken, setCaptchaToken] = useState<string | null>(null);
  const captchaRef = useRef<HCaptcha>(null);

  async function handleSubmit(e: React.FormEvent<HTMLFormElement>) {
    e.preventDefault();
    setLoading(true);

    const formData = new FormData(e.currentTarget);
    const email = formData.get('email') as string;
    const password = formData.get('password') as string;
    const confirmPassword = formData.get('confirm-password') as string;
    const fullName = formData.get('name') as string;

    if (password !== confirmPassword) {
      toast.error('Passwords do not match');
      setLoading(false);
      return;
    }

    if (password.length < 6) {
      toast.error('Password must be at least 6 characters long');
      setLoading(false);
      return;
    }

    if (!captchaToken) {
      toast.error('Please complete the CAPTCHA challenge');
      setLoading(false);
      return;
    }

    const supabase = createClient();
    const { error } = await supabase.auth.signUp({
      email,
      password,
      options: {
        data: {
          full_name: fullName || null,
        },
        emailRedirectTo: `${window.location.origin}/auth/callback`,
        captchaToken,
      },
    });

    if (error) {
      toast.error(error.message);
      // Reset CAPTCHA on error
      captchaRef.current?.resetCaptcha();
      setLoading(false);
    } else {
      toast.success('Check your email to confirm your account!');
      // Reset CAPTCHA after successful signup
      captchaRef.current?.resetCaptcha();
      setCaptchaToken(null);
    }
  }

  async function handleOAuthSignup(provider: OAuthProvider) {
    setOAuthLoading(provider);

    const supabase = createClient();
    const { error } = await supabase.auth.signInWithOAuth({
      provider,
      options: {
        redirectTo: `${window.location.origin}/auth/callback`,
      },
    });

    if (error) {
      toast.error(error.message);
      setOAuthLoading(null);
    }
  }

  return (
    <div className={cn('flex flex-col gap-6', className)} {...props}>
      <Card>
        <CardHeader className="text-center">
          <CardTitle className="text-xl">Create your account</CardTitle>
          <CardDescription>Enter your details below to create your account</CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit}>
            <FieldGroup>
              <div className="flex flex-col gap-4">
                <Button
                  variant="outline"
                  className="w-full"
                  type="button"
                  onClick={() => handleOAuthSignup('google')}
                  disabled={loading || oAuthLoading !== null}
                >
                  <FaGoogle className="h-4 w-4" />
                  {oAuthLoading === 'google' ? 'Loading...' : 'Sign up with Google'}
                </Button>
                <Button
                  variant="outline"
                  className="w-full"
                  type="button"
                  onClick={() => handleOAuthSignup('github')}
                  disabled={loading || oAuthLoading !== null}
                >
                  <FaGithub className="h-4 w-4" />
                  {oAuthLoading === 'github' ? 'Loading...' : 'Sign up with GitHub'}
                </Button>
              </div>
              <div className="relative text-center text-sm after:absolute after:inset-0 after:top-1/2 after:z-0 after:flex after:items-center after:border-t after:border-border">
                <span className="relative z-10 bg-card px-2 text-muted-foreground">
                  Or continue with
                </span>
              </div>
              <Field>
                <FieldLabel htmlFor="name">Full Name</FieldLabel>
                <Input
                  id="name"
                  name="name"
                  type="text"
                  placeholder="John Doe"
                  disabled={loading}
                  autoComplete="name"
                />
              </Field>
              <Field>
                <FieldLabel htmlFor="email">Email</FieldLabel>
                <Input
                  id="email"
                  name="email"
                  type="email"
                  placeholder="john@example.com"
                  required
                  disabled={loading}
                  autoComplete="email"
                />
              </Field>
              <Field>
                <Field className="grid grid-cols-2 gap-4">
                  <Field>
                    <FieldLabel htmlFor="password">Password</FieldLabel>
                    <Input
                      id="password"
                      name="password"
                      type="password"
                      required
                      disabled={loading}
                      autoComplete="new-password"
                      minLength={6}
                    />
                  </Field>
                  <Field>
                    <FieldLabel htmlFor="confirm-password">Confirm Password</FieldLabel>
                    <Input
                      id="confirm-password"
                      name="confirm-password"
                      type="password"
                      required
                      disabled={loading}
                      autoComplete="new-password"
                      minLength={6}
                    />
                  </Field>
                </Field>
                <FieldDescription>Must be at least 6 characters long.</FieldDescription>
              </Field>
              <Field>
                <div className="mt-4 mb-4">
                  <HCaptcha
                    ref={captchaRef}
                    sitekey={process.env.NEXT_PUBLIC_HCAPTCHA_SITE_KEY || ''}
                    onVerify={token => setCaptchaToken(token)}
                    onError={() => toast.error('CAPTCHA verification failed')}
                    onExpire={() => setCaptchaToken(null)}
                  />
                </div>
              </Field>
              <Field>
                <Button type="submit" disabled={loading || !captchaToken}>
                  {loading ? 'Creating account...' : 'Create Account'}
                </Button>
                <FieldDescription className="text-center">
                  Already have an account? <Link href="/login">Sign in</Link>
                </FieldDescription>
              </Field>
            </FieldGroup>
          </form>
        </CardContent>
      </Card>
      <FieldDescription className="text-center text-xs text-muted-foreground">
        By clicking continue, you agree to our{' '}
        <Link href="/terms" className="underline underline-offset-4 hover:text-primary">
          Terms of Service
        </Link>{' '}
        and{' '}
        <Link href="/privacy" className="underline underline-offset-4 hover:text-primary">
          Privacy Policy
        </Link>
        .
      </FieldDescription>
    </div>
  );
}
