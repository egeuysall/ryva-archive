-- name: GetOrganizationMemberByID :one
SELECT * FROM public.organization_members
WHERE id = $1 LIMIT 1;

-- name: GetOrganizationMember :one
SELECT * FROM public.organization_members
WHERE organization_id = $1 AND user_id = $2
LIMIT 1;

-- name: CreateOrganizationMember :one
INSERT INTO public.organization_members (
    organization_id,
    user_id,
    role,
    invited_by
) VALUES (
    $1, $2, $3, $4
)
RETURNING *;

-- name: UpdateOrganizationMemberRole :one
UPDATE public.organization_members
SET
    role = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteOrganizationMember :exec
DELETE FROM public.organization_members
WHERE id = $1;

-- name: DeleteOrganizationMemberByUserAndOrg :exec
DELETE FROM public.organization_members
WHERE organization_id = $1 AND user_id = $2;

-- name: ListOrganizationMembers :many
SELECT * FROM public.organization_members
WHERE organization_id = $1
ORDER BY
    CASE role
        WHEN 'owner' THEN 1
        WHEN 'admin' THEN 2
        WHEN 'member' THEN 3
    END,
    joined_at ASC;

-- name: ListUserMemberships :many
SELECT * FROM public.organization_members
WHERE user_id = $1
ORDER BY joined_at DESC;

-- name: CountOrganizationMembers :one
SELECT COUNT(*) FROM public.organization_members
WHERE organization_id = $1;

-- name: CountOrganizationMembersByRole :one
SELECT COUNT(*) FROM public.organization_members
WHERE organization_id = $1 AND role = $2;

-- name: GetOrganizationMembersDetailed :many
SELECT
    om.id,
    om.organization_id,
    om.user_id,
    om.role,
    om.joined_at,
    om.invited_by,
    u.email,
    u.full_name,
    u.avatar_url,
    inviter.email as invited_by_email,
    inviter.full_name as invited_by_name
FROM public.organization_members om
INNER JOIN public.users u ON u.id = om.user_id
LEFT JOIN public.users inviter ON inviter.id = om.invited_by
WHERE om.organization_id = $1
ORDER BY
    CASE om.role
        WHEN 'owner' THEN 1
        WHEN 'admin' THEN 2
        WHEN 'member' THEN 3
    END,
    om.joined_at ASC;

-- name: IsOrganizationMember :one
SELECT public.is_organization_member($1, $2) AS is_member;

-- name: IsOrganizationAdmin :one
SELECT public.is_organization_admin($1, $2) AS is_admin;

-- name: HasOrganizationRole :one
SELECT public.has_organization_role($1, $2, $3) AS has_role;

-- name: GetUserOrganizationsWithRole :many
SELECT
    o.id as organization_id,
    o.name as organization_name,
    o.slug as organization_slug,
    o.plan as organization_plan,
    om.role as user_role,
    om.joined_at
FROM public.organization_members om
INNER JOIN public.organizations o ON o.id = om.organization_id
WHERE om.user_id = $1 AND o.deleted_at IS NULL
ORDER BY om.joined_at DESC;

-- name: CountOrganizationOwners :one
SELECT COUNT(*) FROM public.organization_members
WHERE organization_id = $1 AND role = 'owner';

-- name: CountOrganizationAdmins :one
SELECT COUNT(*) FROM public.organization_members
WHERE organization_id = $1 AND role IN ('owner', 'admin');

-- name: MemberExists :one
SELECT EXISTS(
    SELECT 1 FROM public.organization_members
    WHERE organization_id = $1 AND user_id = $2
) AS exists;

-- name: MemberExistsWithRole :one
SELECT EXISTS(
    SELECT 1 FROM public.organization_members
    WHERE organization_id = $1 AND user_id = $2 AND role = $3
) AS exists;

-- name: ListOrganizationOwners :many
SELECT
    om.*,
    u.email,
    u.full_name,
    u.avatar_url
FROM public.organization_members om
INNER JOIN public.users u ON u.id = om.user_id
WHERE om.organization_id = $1 AND om.role = 'owner'
ORDER BY om.joined_at ASC;

-- name: ListOrganizationAdmins :many
SELECT
    om.*,
    u.email,
    u.full_name,
    u.avatar_url
FROM public.organization_members om
INNER JOIN public.users u ON u.id = om.user_id
WHERE om.organization_id = $1 AND om.role IN ('owner', 'admin')
ORDER BY
    CASE om.role
        WHEN 'owner' THEN 1
        WHEN 'admin' THEN 2
    END,
    om.joined_at ASC;
