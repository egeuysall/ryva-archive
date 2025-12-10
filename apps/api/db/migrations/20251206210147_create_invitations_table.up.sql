CREATE TYPE public.invitation_status AS ENUM ('pending', 'accepted', 'expired', 'revoked');

CREATE TABLE IF NOT EXISTS public.invitations (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES public.organizations(id) ON DELETE CASCADE,
    email TEXT NOT NULL,
    role public.organization_role NOT NULL DEFAULT 'member',
    token UUID NOT NULL UNIQUE DEFAULT gen_random_uuid(),
    status public.invitation_status NOT NULL DEFAULT 'pending',
    invited_by UUID NOT NULL REFERENCES auth.users(id) ON DELETE CASCADE,
    accepted_by UUID REFERENCES auth.users(id) ON DELETE SET NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    accepted_at TIMESTAMPTZ,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

    CONSTRAINT valid_expiry CHECK (expires_at > created_at),
    CONSTRAINT accepted_fields CHECK (
        (status = 'accepted' AND accepted_at IS NOT NULL AND accepted_by IS NOT NULL) OR
        (status != 'accepted' AND accepted_at IS NULL AND accepted_by IS NULL)
    ),
    CONSTRAINT revoked_fields CHECK (
        (status = 'revoked' AND revoked_at IS NOT NULL) OR
        (status != 'revoked' AND revoked_at IS NULL)
    ),
    CONSTRAINT unique_pending_invitation UNIQUE (organization_id, email, status)
        DEFERRABLE INITIALLY DEFERRED
);

CREATE INDEX idx_invitations_org_id ON public.invitations(organization_id);
CREATE INDEX idx_invitations_email ON public.invitations(email);
CREATE INDEX idx_invitations_token ON public.invitations(token) WHERE status = 'pending';
CREATE INDEX idx_invitations_status ON public.invitations(organization_id, status);
CREATE INDEX idx_invitations_expires_at ON public.invitations(expires_at) WHERE status = 'pending';

CREATE TRIGGER update_invitations_updated_at
    BEFORE UPDATE ON public.invitations
    FOR EACH ROW
    EXECUTE FUNCTION public.update_updated_at_column();

CREATE OR REPLACE FUNCTION public.expire_old_invitations()
RETURNS void
LANGUAGE plpgsql
SECURITY DEFINER SET search_path = ''
AS $$
BEGIN
    UPDATE public.invitations
    SET status = 'expired'
    WHERE status = 'pending'
      AND expires_at < NOW();
END;
$$;

CREATE OR REPLACE FUNCTION public.prevent_inviting_existing_members()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY DEFINER SET search_path = ''
AS $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM public.organization_members om
        JOIN public.users u ON u.id = om.user_id
        WHERE om.organization_id = NEW.organization_id
          AND u.email = NEW.email
    ) THEN
        RAISE EXCEPTION 'User with email % is already a member of this organization', NEW.email;
    END IF;

    RETURN NEW;
END;
$$;

CREATE TRIGGER check_existing_member_before_invite
    BEFORE INSERT ON public.invitations
    FOR EACH ROW
    EXECUTE FUNCTION public.prevent_inviting_existing_members();

CREATE OR REPLACE FUNCTION public.accept_invitation(
    invitation_token UUID,
    accepting_user_id UUID
)
RETURNS TABLE (
    organization_id UUID,
    role public.organization_role
)
LANGUAGE plpgsql
SECURITY DEFINER SET search_path = ''
AS $$
DECLARE
    v_invitation RECORD;
    v_user_email TEXT;
BEGIN
    SELECT email INTO v_user_email
    FROM public.users
    WHERE id = accepting_user_id;

    IF v_user_email IS NULL THEN
        RAISE EXCEPTION 'User not found';
    END IF;

    SELECT * INTO v_invitation
    FROM public.invitations
    WHERE token = invitation_token
    FOR UPDATE;

    IF v_invitation IS NULL THEN
        RAISE EXCEPTION 'Invitation not found';
    END IF;

    IF v_invitation.status != 'pending' THEN
        RAISE EXCEPTION 'Invitation is not pending (status: %)', v_invitation.status;
    END IF;

    IF v_invitation.expires_at < NOW() THEN
        UPDATE public.invitations
        SET status = 'expired'
        WHERE id = v_invitation.id;
        RAISE EXCEPTION 'Invitation has expired';
    END IF;

    IF v_invitation.email != v_user_email THEN
        RAISE EXCEPTION 'Invitation email does not match user email';
    END IF;

    INSERT INTO public.organization_members (organization_id, user_id, role, invited_by)
    VALUES (v_invitation.organization_id, accepting_user_id, v_invitation.role, v_invitation.invited_by);

    UPDATE public.invitations
    SET status = 'accepted',
        accepted_by = accepting_user_id,
        accepted_at = NOW()
    WHERE id = v_invitation.id;

    RETURN QUERY
    SELECT v_invitation.organization_id, v_invitation.role;
END;
$$;
