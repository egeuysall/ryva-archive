CREATE OR REPLACE FUNCTION public.get_user_organizations(user_id_param UUID)
RETURNS TABLE (
    organization_id UUID,
    organization_name TEXT,
    organization_slug TEXT,
    organization_plan public.organization_plan,
    user_role public.organization_role,
    joined_at TIMESTAMPTZ
)
LANGUAGE plpgsql
STABLE
SECURITY DEFINER SET search_path = ''
AS $$
BEGIN
    RETURN QUERY
    SELECT
        o.id,
        o.name,
        o.slug,
        o.plan,
        om.role,
        om.joined_at
    FROM public.organizations o
    INNER JOIN public.organization_members om ON o.id = om.organization_id
    WHERE om.user_id = user_id_param
      AND o.deleted_at IS NULL
    ORDER BY om.joined_at DESC;
END;
$$;

CREATE OR REPLACE FUNCTION public.is_organization_member(
    user_id_param UUID,
    org_id_param UUID
)
RETURNS BOOLEAN
LANGUAGE plpgsql
STABLE
SECURITY DEFINER SET search_path = ''
AS $$
BEGIN
    RETURN EXISTS (
        SELECT 1
        FROM public.organization_members
        WHERE user_id = user_id_param
          AND organization_id = org_id_param
    );
END;
$$;

CREATE OR REPLACE FUNCTION public.has_organization_role(
    user_id_param UUID,
    org_id_param UUID,
    required_role public.organization_role
)
RETURNS BOOLEAN
LANGUAGE plpgsql
STABLE
SECURITY DEFINER SET search_path = ''
AS $$
DECLARE
    user_role public.organization_role;
BEGIN
    SELECT role INTO user_role
    FROM public.organization_members
    WHERE user_id = user_id_param
      AND organization_id = org_id_param;

    IF user_role IS NULL THEN
        RETURN FALSE;
    END IF;

    IF user_role = 'owner' THEN
        RETURN TRUE;
    END IF;

    IF user_role = 'admin' AND required_role IN ('admin', 'member') THEN
        RETURN TRUE;
    END IF;

    IF user_role = 'member' AND required_role = 'member' THEN
        RETURN TRUE;
    END IF;

    RETURN FALSE;
END;
$$;

CREATE OR REPLACE FUNCTION public.is_organization_admin(
    user_id_param UUID,
    org_id_param UUID
)
RETURNS BOOLEAN
LANGUAGE plpgsql
STABLE
SECURITY DEFINER SET search_path = ''
AS $$
BEGIN
    RETURN EXISTS (
        SELECT 1
        FROM public.organization_members
        WHERE user_id = user_id_param
          AND organization_id = org_id_param
          AND role IN ('owner', 'admin')
    );
END;
$$;

CREATE OR REPLACE FUNCTION public.get_organization_by_subdomain(subdomain_param TEXT)
RETURNS TABLE (
    id UUID,
    name TEXT,
    slug TEXT,
    plan public.organization_plan,
    settings JSONB
)
LANGUAGE plpgsql
STABLE
SECURITY DEFINER SET search_path = ''
AS $$
BEGIN
    RETURN QUERY
    SELECT
        o.id,
        o.name,
        o.slug,
        o.plan,
        o.settings
    FROM public.organizations o
    WHERE o.slug = LOWER(subdomain_param)
      AND o.deleted_at IS NULL
    LIMIT 1;
END;
$$;

CREATE OR REPLACE FUNCTION public.get_organization_members_detailed(org_id_param UUID)
RETURNS TABLE (
    member_id UUID,
    user_id UUID,
    user_email TEXT,
    user_full_name TEXT,
    user_avatar_url TEXT,
    role public.organization_role,
    joined_at TIMESTAMPTZ,
    invited_by UUID
)
LANGUAGE plpgsql
STABLE
SECURITY DEFINER SET search_path = ''
AS $$
BEGIN
    RETURN QUERY
    SELECT
        om.id,
        u.id,
        u.email,
        u.full_name,
        u.avatar_url,
        om.role,
        om.joined_at,
        om.invited_by
    FROM public.organization_members om
    INNER JOIN public.users u ON u.id = om.user_id
    WHERE om.organization_id = org_id_param
    ORDER BY
        CASE om.role
            WHEN 'owner' THEN 1
            WHEN 'admin' THEN 2
            WHEN 'member' THEN 3
        END,
        om.joined_at ASC;
END;
$$;

CREATE OR REPLACE FUNCTION public.get_pending_invitations(org_id_param UUID)
RETURNS TABLE (
    invitation_id UUID,
    email TEXT,
    role public.organization_role,
    invited_by_email TEXT,
    invited_by_name TEXT,
    expires_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ
)
LANGUAGE plpgsql
SECURITY DEFINER SET search_path = ''
AS $$
BEGIN
    PERFORM public.expire_old_invitations();

    RETURN QUERY
    SELECT
        i.id,
        i.email,
        i.role,
        u.email,
        u.full_name,
        i.expires_at,
        i.created_at
    FROM public.invitations i
    INNER JOIN public.users u ON u.id = i.invited_by
    WHERE i.organization_id = org_id_param
      AND i.status = 'pending'
    ORDER BY i.created_at DESC;
END;
$$;

CREATE OR REPLACE FUNCTION public.is_subdomain_available(subdomain_param TEXT)
RETURNS BOOLEAN
LANGUAGE plpgsql
STABLE
SECURITY DEFINER SET search_path = ''
AS $$
BEGIN
    IF public.is_subdomain_reserved(subdomain_param) THEN
        RETURN FALSE;
    END IF;

    RETURN NOT EXISTS (
        SELECT 1
        FROM public.organizations
        WHERE slug = LOWER(subdomain_param)
          AND deleted_at IS NULL
    );
END;
$$;

CREATE OR REPLACE FUNCTION public.soft_delete_organization(org_id_param UUID)
RETURNS void
LANGUAGE plpgsql
SECURITY DEFINER SET search_path = ''
AS $$
BEGIN
    UPDATE public.organizations
    SET deleted_at = NOW()
    WHERE id = org_id_param
      AND deleted_at IS NULL;
END;
$$;
