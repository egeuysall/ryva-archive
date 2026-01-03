-- Add 'personal' to organization_plan enum
-- This must be in a separate transaction from any usage of the new value
ALTER TYPE public.organization_plan ADD VALUE IF NOT EXISTS 'personal';
