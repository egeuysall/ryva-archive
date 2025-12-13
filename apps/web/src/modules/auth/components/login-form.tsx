'use client';

import { useState, useRef } from 'react';
import { useRouter } from 'next/navigation';
import { createClient } from '@/lib/supabase/client';
import { cn } from '@/lib/utils';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { toast } from 'sonner';
import Link from 'next/link';
import { FaGoogle, FaGithub } from 'react-icons/fa';
import type { OAuthProvider } from '@/modules/auth/types';
import HCaptcha from '@hcaptcha/react-hcaptcha';

export function LoginForm({ className, ...props }: React.ComponentPropsWithoutRef<'div'>) {
  const router = useRouter();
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

    if (!captchaToken) {
      toast.error('Please complete the CAPTCHA challenge');
      setLoading(false);
      return;
    }

    const supabase = createClient();
    const { error } = await supabase.auth.signInWithPassword({
      email,
      password,
      options: {
        captchaToken,
      },
    });

    if (error) {
      toast.error(error.message);
      // Reset CAPTCHA on error
      captchaRef.current?.resetCaptcha();
      setLoading(false);
    } else {
      toast.success('Welcome back!');
      // Reset CAPTCHA after successful login
      captchaRef.current?.resetCaptcha();
      setCaptchaToken(null);
      router.push('/app');
      router.refresh();
    }
  }

  async function handleOAuthLogin(provider: OAuthProvider) {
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
          <CardTitle className="text-xl">Welcome back</CardTitle>
          <CardDescription>Login to your Ryva account</CardDescription>
        </CardHeader>
        <CardContent>
          <form onSubmit={handleSubmit}>
            <div className="grid gap-6">
              <div className="flex flex-col gap-4">
                <Button
                  variant="outline"
                  className="w-full"
                  type="button"
                  onClick={() => handleOAuthLogin('google')}
                  disabled={loading || oAuthLoading !== null}
                >
                  <FaGoogle className="h-4 w-4" />
                  {oAuthLoading === 'google' ? 'Loading...' : 'Login with Google'}
                </Button>
                <Button
                  variant="outline"
                  className="w-full"
                  type="button"
                  onClick={() => handleOAuthLogin('github')}
                  disabled={loading || oAuthLoading !== null}
                >
                  <FaGithub className="h-4 w-4" />
                  {oAuthLoading === 'github' ? 'Loading...' : 'Login with GitHub'}
                </Button>
              </div>
              <div className="relative text-center text-sm after:absolute after:inset-0 after:top-1/2 after:z-0 after:flex after:items-center after:border-t after:border-border">
                <span className="relative z-10 bg-card px-2 text-muted-foreground text-sm">
                  Or continue with
                </span>
              </div>
              <div className="grid gap-6">
                <div className="grid gap-2">
                  <Label htmlFor="email">Email</Label>
                  <Input
                    id="email"
                    name="email"
                    type="email"
                    placeholder="john@example.com"
                    required
                    disabled={loading}
                    autoComplete="email"
                  />
                </div>
                <div className="grid gap-2">
                  <div className="flex items-center">
                    <Label htmlFor="password">Password</Label>
                    <Link
                      href="/forgot-password"
                      className="ml-auto text-sm underline-offset-4 hover:underline"
                    >
                      Forgot your password?
                    </Link>
                  </div>
                  <Input
                    id="password"
                    name="password"
                    type="password"
                    required
                    disabled={loading}
                    autoComplete="current-password"
                  />
                </div>
                <div className="mt-4 mb-4">
                  <HCaptcha
                    ref={captchaRef}
                    sitekey={process.env.NEXT_PUBLIC_HCAPTCHA_SITE_KEY || ''}
                    onVerify={token => setCaptchaToken(token)}
                    onError={() => toast.error('CAPTCHA verification failed')}
                    onExpire={() => setCaptchaToken(null)}
                  />
                </div>
                <Button type="submit" className="w-full" disabled={loading || !captchaToken}>
                  {loading ? 'Signing in...' : 'Login'}
                </Button>
              </div>
              <div className="text-center text-muted-foreground text-sm">
                Don&apos;t have an account?{' '}
                <Link href="/signup" className="underline underline-offset-4">
                  Sign up
                </Link>
              </div>
            </div>
          </form>
        </CardContent>
      </Card>
      <div className="text-center text-xs text-muted-foreground">
        By clicking continue, you agree to our{' '}
        <Link href="/terms" className="underline underline-offset-4 hover:text-primary">
          Terms of Service
        </Link>{' '}
        and{' '}
        <Link href="/privacy" className="underline underline-offset-4 hover:text-primary">
          Privacy Policy
        </Link>
        .
      </div>
    </div>
  );
}
