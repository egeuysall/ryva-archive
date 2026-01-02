-- Remove the constraint that requires slug for paid plans
-- This allows users to upgrade to paid plans and set slug later
ALTER TABLE public.organizations DROP CONSTRAINT IF EXISTS slug_required_for_paid_plans;

-- Add new constraint: free plan cannot have a slug, but paid plans can optionally have one
ALTER TABLE public.organizations
ADD CONSTRAINT slug_optional_for_paid_plans
CHECK (
  (plan = 'free' AND slug IS NULL)
  OR
  (plan IN ('personal', 'team', 'enterprise'))
);

COMMENT ON CONSTRAINT slug_optional_for_paid_plans ON public.organizations
IS 'Free plan cannot have a slug. Paid plans can optionally set a slug for custom subdomain.';
