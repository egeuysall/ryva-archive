-- Update constraint to include personal plan slug requirement
-- This is in a separate migration to avoid PostgreSQL enum safety restriction
ALTER TABLE public.organizations DROP CONSTRAINT IF EXISTS slug_required_for_paid_plans;

ALTER TABLE public.organizations ADD CONSTRAINT slug_required_for_paid_plans CHECK (
    (plan = 'free' AND slug IS NULL) OR
    (plan IN ('personal', 'team', 'enterprise') AND slug IS NOT NULL)
);
