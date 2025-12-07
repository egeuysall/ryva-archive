-- Add application-specific fields to users table
ALTER TABLE public.users
    ADD COLUMN IF NOT EXISTS onboarding_completed BOOLEAN NOT NULL DEFAULT false,
    ADD COLUMN IF NOT EXISTS preferences JSONB NOT NULL DEFAULT '{}';

-- Index for faster queries on onboarding status
CREATE INDEX IF NOT EXISTS idx_users_onboarding ON public.users(onboarding_completed)
    WHERE onboarding_completed = false;

-- Add helpful comment
COMMENT ON COLUMN public.users.onboarding_completed IS 'Whether user has completed the onboarding flow';
COMMENT ON COLUMN public.users.preferences IS 'User application preferences (theme, notifications, etc.)';
