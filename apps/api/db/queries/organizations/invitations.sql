-- name: GetInvitationByID :one
SELECT * FROM public.invitations
WHERE id = $1 LIMIT 1;

-- name: GetInvitationByToken :one
SELECT * FROM public.invitations
WHERE token = $1 AND status = 'pending'
LIMIT 1;

-- name: CreateInvitation :one
INSERT INTO public.invitations (
    organization_id,
    email,
    role,
    invited_by,
    expires_at
) VALUES (
    $1, $2, $3, $4, $5
)
RETURNING *;

-- name: UpdateInvitationStatus :one
UPDATE public.invitations
SET
    status = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: AcceptInvitation :one
UPDATE public.invitations
SET
    status = 'accepted',
    accepted_by = $2,
    accepted_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND status = 'pending'
RETURNING *;

-- name: RevokeInvitation :one
UPDATE public.invitations
SET
    status = 'revoked',
    revoked_at = NOW(),
    updated_at = NOW()
WHERE id = $1 AND status = 'pending'
RETURNING *;

-- name: DeleteInvitation :exec
DELETE FROM public.invitations
WHERE id = $1;

-- name: ListOrganizationInvitations :many
SELECT * FROM public.invitations
WHERE organization_id = $1
ORDER BY created_at DESC;

-- name: ListPendingInvitations :many
SELECT * FROM public.invitations
WHERE organization_id = $1 AND status = 'pending'
ORDER BY created_at DESC;

-- name: ListUserInvitations :many
SELECT * FROM public.invitations
WHERE email = $1 AND status = 'pending'
ORDER BY created_at DESC;

-- name: ListUserInvitationsDetailed :many
SELECT
    i.*,
    o.name as organization_name,
    o.slug as organization_slug,
    o.plan as organization_plan,
    inviter.email as invited_by_email,
    inviter.full_name as invited_by_name,
    inviter.avatar_url as invited_by_avatar
FROM public.invitations i
INNER JOIN public.organizations o ON o.id = i.organization_id
INNER JOIN public.users inviter ON inviter.id = i.invited_by
WHERE i.email = $1 AND i.status = 'pending'
ORDER BY i.created_at DESC;

-- name: CountOrganizationInvitations :one
SELECT COUNT(*) FROM public.invitations
WHERE organization_id = $1;

-- name: CountPendingInvitations :one
SELECT COUNT(*) FROM public.invitations
WHERE organization_id = $1 AND status = 'pending';

-- name: GetInvitationWithDetails :one
SELECT
    i.*,
    o.name as organization_name,
    o.slug as organization_slug,
    o.plan as organization_plan,
    inviter.email as invited_by_email,
    inviter.full_name as invited_by_name,
    inviter.avatar_url as invited_by_avatar
FROM public.invitations i
INNER JOIN public.organizations o ON o.id = i.organization_id
INNER JOIN public.users inviter ON inviter.id = i.invited_by
WHERE i.id = $1
LIMIT 1;

-- name: GetInvitationByTokenWithDetails :one
SELECT
    i.*,
    o.name as organization_name,
    o.slug as organization_slug,
    o.plan as organization_plan,
    inviter.email as invited_by_email,
    inviter.full_name as invited_by_name,
    inviter.avatar_url as invited_by_avatar
FROM public.invitations i
INNER JOIN public.organizations o ON o.id = i.organization_id
INNER JOIN public.users inviter ON inviter.id = i.invited_by
WHERE i.token = $1 AND i.status = 'pending'
LIMIT 1;

-- name: ListPendingInvitationsDetailed :many
SELECT
    i.*,
    o.name as organization_name,
    o.slug as organization_slug,
    inviter.email as invited_by_email,
    inviter.full_name as invited_by_name
FROM public.invitations i
INNER JOIN public.organizations o ON o.id = i.organization_id
INNER JOIN public.users inviter ON inviter.id = i.invited_by
WHERE i.organization_id = $1 AND i.status = 'pending'
ORDER BY i.created_at DESC;

-- name: ExpireOldInvitations :exec
UPDATE public.invitations
SET status = 'expired', updated_at = NOW()
WHERE status = 'pending' AND expires_at < NOW();

-- name: InvitationExists :one
SELECT EXISTS(
    SELECT 1 FROM public.invitations
    WHERE id = $1
) AS exists;

-- name: PendingInvitationExists :one
SELECT EXISTS(
    SELECT 1 FROM public.invitations
    WHERE organization_id = $1 AND email = $2 AND status = 'pending'
) AS exists;

-- name: GetPendingInvitationByEmail :one
SELECT * FROM public.invitations
WHERE organization_id = $1 AND email = $2 AND status = 'pending'
LIMIT 1;

-- name: CountInvitationsByStatus :one
SELECT COUNT(*) FROM public.invitations
WHERE organization_id = $1 AND status = $2;

-- name: ListExpiredInvitations :many
SELECT * FROM public.invitations
WHERE organization_id = $1 AND status = 'expired'
ORDER BY created_at DESC;

-- name: DeleteExpiredInvitations :exec
DELETE FROM public.invitations
WHERE status = 'expired' AND created_at < NOW() - INTERVAL '30 days';

-- name: DeleteRevokedInvitations :exec
DELETE FROM public.invitations
WHERE status = 'revoked' AND revoked_at < NOW() - INTERVAL '30 days';
