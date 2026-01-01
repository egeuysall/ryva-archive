-- Restore original constraint (excluding personal)
ALTER TABLE public.organizations DROP CONSTRAINT IF EXISTS slug_required_for_paid_plans;

ALTER TABLE public.organizations ADD CONSTRAINT slug_required_for_paid_plans CHECK (
    (plan = 'free' AND slug IS NULL) OR
    (plan IN ('team', 'enterprise') AND slug IS NOT NULL)
);
