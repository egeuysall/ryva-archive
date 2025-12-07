ALTER TABLE public.users ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.organizations ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.organization_members ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.invitations ENABLE ROW LEVEL SECURITY;


CREATE POLICY "Users can view own profile"
    ON public.users
    FOR SELECT
    USING (auth.uid() = id);

CREATE POLICY "Users can update own profile"
    ON public.users
    FOR UPDATE
    USING (auth.uid() = id)
    WITH CHECK (auth.uid() = id);

CREATE POLICY "Users can view org members profiles"
    ON public.users
    FOR SELECT
    USING (
        EXISTS (
            SELECT 1 FROM public.organization_members om1
            INNER JOIN public.organization_members om2 ON om1.organization_id = om2.organization_id
            WHERE om1.user_id = auth.uid()
              AND om2.user_id = users.id
        )
    );

CREATE POLICY "Service role has full access to users"
    ON public.users
    FOR ALL
    USING (auth.jwt()->>'role' = 'service_role')
    WITH CHECK (auth.jwt()->>'role' = 'service_role');


CREATE POLICY "Users can view their organizations"
    ON public.organizations
    FOR SELECT
    USING (
        EXISTS (
            SELECT 1 FROM public.organization_members
            WHERE organization_id = organizations.id
              AND user_id = auth.uid()
        )
        AND deleted_at IS NULL
    );

CREATE POLICY "Authenticated users can create organizations"
    ON public.organizations
    FOR INSERT
    WITH CHECK (
        auth.uid() = created_by
        AND deleted_at IS NULL
    );

CREATE POLICY "Owners can update organizations"
    ON public.organizations
    FOR UPDATE
    USING (
        EXISTS (
            SELECT 1 FROM public.organization_members
            WHERE organization_id = organizations.id
              AND user_id = auth.uid()
              AND role = 'owner'
        )
    )
    WITH CHECK (
        EXISTS (
            SELECT 1 FROM public.organization_members
            WHERE organization_id = organizations.id
              AND user_id = auth.uid()
              AND role = 'owner'
        )
    );

CREATE POLICY "Owners can delete organizations"
    ON public.organizations
    FOR UPDATE
    USING (
        EXISTS (
            SELECT 1 FROM public.organization_members
            WHERE organization_id = organizations.id
              AND user_id = auth.uid()
              AND role = 'owner'
        )
    );

CREATE POLICY "Service role has full access to organizations"
    ON public.organizations
    FOR ALL
    USING (auth.jwt()->>'role' = 'service_role')
    WITH CHECK (auth.jwt()->>'role' = 'service_role');


CREATE POLICY "Members can view org members"
    ON public.organization_members
    FOR SELECT
    USING (
        EXISTS (
            SELECT 1 FROM public.organization_members om
            WHERE om.organization_id = organization_members.organization_id
              AND om.user_id = auth.uid()
        )
    );

CREATE POLICY "Users can view own memberships"
    ON public.organization_members
    FOR SELECT
    USING (user_id = auth.uid());

CREATE POLICY "Admins can add members"
    ON public.organization_members
    FOR INSERT
    WITH CHECK (
        EXISTS (
            SELECT 1 FROM public.organization_members om
            WHERE om.organization_id = organization_members.organization_id
              AND om.user_id = auth.uid()
              AND om.role IN ('owner', 'admin')
        )
        OR user_id = auth.uid()  -- Allow adding self (via invitation acceptance)
    );

CREATE POLICY "Admins can update member roles"
    ON public.organization_members
    FOR UPDATE
    USING (
        EXISTS (
            SELECT 1 FROM public.organization_members om
            WHERE om.organization_id = organization_members.organization_id
              AND om.user_id = auth.uid()
              AND om.role IN ('owner', 'admin')
        )
        AND user_id != auth.uid()  -- Cannot change own role
    )
    WITH CHECK (
        EXISTS (
            SELECT 1 FROM public.organization_members om
            WHERE om.organization_id = organization_members.organization_id
              AND om.user_id = auth.uid()
              AND om.role IN ('owner', 'admin')
        )
    );

CREATE POLICY "Admins can remove members"
    ON public.organization_members
    FOR DELETE
    USING (
        EXISTS (
            SELECT 1 FROM public.organization_members om
            WHERE om.organization_id = organization_members.organization_id
              AND om.user_id = auth.uid()
              AND om.role IN ('owner', 'admin')
        )
        AND user_id != auth.uid()  -- Cannot remove self
    );

CREATE POLICY "Users can leave organizations"
    ON public.organization_members
    FOR DELETE
    USING (user_id = auth.uid());

CREATE POLICY "Service role has full access to members"
    ON public.organization_members
    FOR ALL
    USING (auth.jwt()->>'role' = 'service_role')
    WITH CHECK (auth.jwt()->>'role' = 'service_role');


CREATE POLICY "Members can view org invitations"
    ON public.invitations
    FOR SELECT
    USING (
        EXISTS (
            SELECT 1 FROM public.organization_members
            WHERE organization_id = invitations.organization_id
              AND user_id = auth.uid()
        )
    );

CREATE POLICY "Users can view their invitations"
    ON public.invitations
    FOR SELECT
    USING (
        email = (SELECT email FROM public.users WHERE id = auth.uid())
    );

CREATE POLICY "Admins can create invitations"
    ON public.invitations
    FOR INSERT
    WITH CHECK (
        EXISTS (
            SELECT 1 FROM public.organization_members
            WHERE organization_id = invitations.organization_id
              AND user_id = auth.uid()
              AND role IN ('owner', 'admin')
        )
        AND invited_by = auth.uid()
        AND status = 'pending'
    );

CREATE POLICY "Admins can update invitations"
    ON public.invitations
    FOR UPDATE
    USING (
        EXISTS (
            SELECT 1 FROM public.organization_members
            WHERE organization_id = invitations.organization_id
              AND user_id = auth.uid()
              AND role IN ('owner', 'admin')
        )
    )
    WITH CHECK (
        EXISTS (
            SELECT 1 FROM public.organization_members
            WHERE organization_id = invitations.organization_id
              AND user_id = auth.uid()
              AND role IN ('owner', 'admin')
        )
    );

CREATE POLICY "Users can accept their invitations"
    ON public.invitations
    FOR UPDATE
    USING (
        email = (SELECT email FROM public.users WHERE id = auth.uid())
        AND status = 'pending'
    )
    WITH CHECK (
        status IN ('accepted', 'pending')
        AND accepted_by = auth.uid()
    );

CREATE POLICY "Admins can delete invitations"
    ON public.invitations
    FOR DELETE
    USING (
        EXISTS (
            SELECT 1 FROM public.organization_members
            WHERE organization_id = invitations.organization_id
              AND user_id = auth.uid()
              AND role IN ('owner', 'admin')
        )
    );

CREATE POLICY "Service role has full access to invitations"
    ON public.invitations
    FOR ALL
    USING (auth.jwt()->>'role' = 'service_role')
    WITH CHECK (auth.jwt()->>'role' = 'service_role');


ALTER TABLE public.reserved_subdomains ENABLE ROW LEVEL SECURITY;

CREATE POLICY "Anyone can read reserved subdomains"
    ON public.reserved_subdomains
    FOR SELECT
    USING (true);

CREATE POLICY "Only service role can modify reserved subdomains"
    ON public.reserved_subdomains
    FOR ALL
    USING (auth.jwt()->>'role' = 'service_role')
    WITH CHECK (auth.jwt()->>'role' = 'service_role');

COMMENT ON POLICY "Users can view own profile" ON public.users IS 'Users can view their own profile data';
COMMENT ON POLICY "Users can view org members profiles" ON public.users IS 'Users can view profiles of other members in their organizations';
COMMENT ON POLICY "Users can view their organizations" ON public.organizations IS 'Users can only see organizations they are members of';
COMMENT ON POLICY "Owners can update organizations" ON public.organizations IS 'Only organization owners can update organization details';
COMMENT ON POLICY "Members can view org members" ON public.organization_members IS 'Organization members can view all members of their organization';
COMMENT ON POLICY "Admins can create invitations" ON public.invitations IS 'Only owners and admins can invite new members';
