-- WARNING: Rolling back this migration requires careful consideration
-- PostgreSQL does not support removing enum values directly
-- This rollback will only work if no organizations use the 'personal' plan

-- Step 1: Check if any organizations use 'personal' plan
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM public.organizations WHERE plan = 'personal') THEN
        RAISE EXCEPTION 'Cannot rollback: organizations with personal plan exist';
    END IF;
END $$;

-- Step 2: Create new enum without 'personal'
CREATE TYPE public.organization_plan_new AS ENUM ('free', 'team', 'enterprise');

-- Step 3: Alter table to use new enum (this will fail if personal plans exist)
ALTER TABLE public.organizations
    ALTER COLUMN plan TYPE public.organization_plan_new
    USING plan::text::public.organization_plan_new;

-- Step 4: Drop old enum and rename new one
DROP TYPE public.organization_plan;
ALTER TYPE public.organization_plan_new RENAME TO organization_plan;
