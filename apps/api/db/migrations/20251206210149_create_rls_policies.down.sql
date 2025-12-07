

DROP POLICY IF EXISTS "Only service role can modify reserved subdomains" ON public.reserved_subdomains;
DROP POLICY IF EXISTS "Anyone can read reserved subdomains" ON public.reserved_subdomains;
ALTER TABLE public.reserved_subdomains DISABLE ROW LEVEL SECURITY;


DROP POLICY IF EXISTS "Service role has full access to invitations" ON public.invitations;
DROP POLICY IF EXISTS "Admins can delete invitations" ON public.invitations;
DROP POLICY IF EXISTS "Users can accept their invitations" ON public.invitations;
DROP POLICY IF EXISTS "Admins can update invitations" ON public.invitations;
DROP POLICY IF EXISTS "Admins can create invitations" ON public.invitations;
DROP POLICY IF EXISTS "Users can view their invitations" ON public.invitations;
DROP POLICY IF EXISTS "Members can view org invitations" ON public.invitations;
ALTER TABLE public.invitations DISABLE ROW LEVEL SECURITY;


DROP POLICY IF EXISTS "Service role has full access to members" ON public.organization_members;
DROP POLICY IF EXISTS "Users can leave organizations" ON public.organization_members;
DROP POLICY IF EXISTS "Admins can remove members" ON public.organization_members;
DROP POLICY IF EXISTS "Admins can update member roles" ON public.organization_members;
DROP POLICY IF EXISTS "Admins can add members" ON public.organization_members;
DROP POLICY IF EXISTS "Users can view own memberships" ON public.organization_members;
DROP POLICY IF EXISTS "Members can view org members" ON public.organization_members;
ALTER TABLE public.organization_members DISABLE ROW LEVEL SECURITY;


DROP POLICY IF EXISTS "Service role has full access to organizations" ON public.organizations;
DROP POLICY IF EXISTS "Owners can delete organizations" ON public.organizations;
DROP POLICY IF EXISTS "Owners can update organizations" ON public.organizations;
DROP POLICY IF EXISTS "Authenticated users can create organizations" ON public.organizations;
DROP POLICY IF EXISTS "Users can view their organizations" ON public.organizations;
ALTER TABLE public.organizations DISABLE ROW LEVEL SECURITY;


DROP POLICY IF EXISTS "Service role has full access to users" ON public.users;
DROP POLICY IF EXISTS "Users can view org members profiles" ON public.users;
DROP POLICY IF EXISTS "Users can update own profile" ON public.users;
DROP POLICY IF EXISTS "Users can view own profile" ON public.users;
ALTER TABLE public.users DISABLE ROW LEVEL SECURITY;
