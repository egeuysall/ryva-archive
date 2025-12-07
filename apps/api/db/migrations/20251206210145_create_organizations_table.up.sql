CREATE TYPE public.organization_plan AS ENUM ('free', 'team', 'enterprise');

CREATE TABLE IF NOT EXISTS public.organizations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL,
    slug TEXT UNIQUE,
    plan public.organization_plan NOT NULL DEFAULT 'free',
    settings JSONB NOT NULL DEFAULT '{}',
    created_by UUID NOT NULL REFERENCES auth.users(id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ,

    CONSTRAINT slug_format CHECK (
        slug IS NULL OR (
            slug ~ '^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$' AND
            LENGTH(slug) >= 3 AND
            LENGTH(slug) <= 63
        )
    ),
    CONSTRAINT slug_required_for_paid_plans CHECK (
        (plan = 'free' AND slug IS NULL) OR
        (plan IN ('team', 'enterprise') AND slug IS NOT NULL)
    )
);

CREATE INDEX idx_organizations_slug ON public.organizations(slug) WHERE slug IS NOT NULL;
CREATE INDEX idx_organizations_created_by ON public.organizations(created_by);
CREATE INDEX idx_organizations_plan ON public.organizations(plan);
CREATE INDEX idx_organizations_deleted_at ON public.organizations(deleted_at) WHERE deleted_at IS NULL;

CREATE TRIGGER update_organizations_updated_at
    BEFORE UPDATE ON public.organizations
    FOR EACH ROW
    EXECUTE FUNCTION public.update_updated_at_column();

CREATE TABLE IF NOT EXISTS public.reserved_subdomains (
    subdomain TEXT PRIMARY KEY,
    reason TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE OR REPLACE FUNCTION public.is_subdomain_reserved(subdomain_to_check TEXT)
RETURNS BOOLEAN
LANGUAGE plpgsql
STABLE
SECURITY DEFINER SET search_path = ''
AS $$
BEGIN
    RETURN EXISTS (
        SELECT 1 FROM public.reserved_subdomains
        WHERE subdomain = LOWER(subdomain_to_check)
    );
END;
$$;
