-- Restore the original constraint that requires slug for paid plans
ALTER TABLE public.organizations DROP CONSTRAINT IF EXISTS slug_optional_for_paid_plans;

ALTER TABLE public.organizations
ADD CONSTRAINT slug_required_for_paid_plans
CHECK (
  (plan = 'free' AND slug IS NULL)
  OR
  (plan IN ('personal', 'team', 'enterprise') AND slug IS NOT NULL)
);
