DROP FUNCTION IF EXISTS public.soft_delete_organization(UUID);
DROP FUNCTION IF EXISTS public.is_subdomain_available(TEXT);
DROP FUNCTION IF EXISTS public.get_pending_invitations(UUID);
DROP FUNCTION IF EXISTS public.get_organization_members_detailed(UUID);
DROP FUNCTION IF EXISTS public.get_organization_by_subdomain(TEXT);
DROP FUNCTION IF EXISTS public.is_organization_admin(UUID, UUID);
DROP FUNCTION IF EXISTS public.has_organization_role(UUID, UUID, public.organization_role);
DROP FUNCTION IF EXISTS public.is_organization_member(UUID, UUID);
DROP FUNCTION IF EXISTS public.get_user_organizations(UUID);
