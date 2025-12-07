DROP FUNCTION IF EXISTS public.is_subdomain_reserved(TEXT);
DROP TABLE IF EXISTS public.reserved_subdomains CASCADE;
DROP TRIGGER IF EXISTS update_organizations_updated_at ON public.organizations;
DROP INDEX IF EXISTS public.idx_organizations_deleted_at;
DROP INDEX IF EXISTS public.idx_organizations_plan;
DROP INDEX IF EXISTS public.idx_organizations_created_by;
DROP INDEX IF EXISTS public.idx_organizations_slug;
DROP TABLE IF EXISTS public.organizations CASCADE;
DROP TYPE IF EXISTS public.organization_plan;
