-- Remove application-specific fields from users table
DROP INDEX IF EXISTS idx_users_onboarding;

ALTER TABLE public.users
    DROP COLUMN IF EXISTS preferences,
    DROP COLUMN IF EXISTS onboarding_completed;
