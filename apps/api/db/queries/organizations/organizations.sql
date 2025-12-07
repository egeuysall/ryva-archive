-- name: GetOrganizationByID :one
SELECT * FROM public.organizations
WHERE id = $1 AND deleted_at IS NULL
LIMIT 1;

-- name: GetOrganizationBySlug :one
SELECT * FROM public.organizations
WHERE slug = $1 AND deleted_at IS NULL
LIMIT 1;

-- name: CreateOrganization :one
INSERT INTO public.organizations (
    name,
    slug,
    plan,
    settings,
    created_by
) VALUES (
    $1, $2, $3, $4, $5
)
RETURNING *;

-- name: UpdateOrganization :one
UPDATE public.organizations
SET
    name = COALESCE(sqlc.narg('name'), name),
    slug = COALESCE(sqlc.narg('slug'), slug),
    plan = COALESCE(sqlc.narg('plan'), plan),
    settings = COALESCE(sqlc.narg('settings'), settings),
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: UpdateOrganizationName :one
UPDATE public.organizations
SET
    name = $2,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: UpdateOrganizationSlug :one
UPDATE public.organizations
SET
    slug = $2,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: UpdateOrganizationPlan :one
UPDATE public.organizations
SET
    plan = $2,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: UpdateOrganizationSettings :one
UPDATE public.organizations
SET
    settings = $2,
    updated_at = NOW()
WHERE id = $1 AND deleted_at IS NULL
RETURNING *;

-- name: SoftDeleteOrganization :exec
UPDATE public.organizations
SET deleted_at = NOW()
WHERE id = $1 AND deleted_at IS NULL;

-- name: RestoreOrganization :exec
UPDATE public.organizations
SET deleted_at = NULL
WHERE id = $1;

-- name: HardDeleteOrganization :exec
DELETE FROM public.organizations
WHERE id = $1;

-- name: ListOrganizations :many
SELECT * FROM public.organizations
WHERE deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListUserOrganizations :many
SELECT o.*
FROM public.organizations o
INNER JOIN public.organization_members om ON o.id = om.organization_id
WHERE om.user_id = $1 AND o.deleted_at IS NULL
ORDER BY om.joined_at DESC;

-- name: CountOrganizations :one
SELECT COUNT(*) FROM public.organizations
WHERE deleted_at IS NULL;

-- name: CountUserOrganizations :one
SELECT COUNT(*) FROM public.organizations o
INNER JOIN public.organization_members om ON o.id = om.organization_id
WHERE om.user_id = $1 AND o.deleted_at IS NULL;

-- name: IsSubdomainAvailable :one
SELECT public.is_subdomain_available($1::TEXT)::BOOLEAN AS available;

-- name: IsSubdomainReserved :one
SELECT public.is_subdomain_reserved($1::TEXT)::BOOLEAN AS reserved;

-- name: GetOrganizationWithMembers :one
SELECT
    o.*,
    COALESCE(
        json_agg(
            json_build_object(
                'user_id', u.id,
                'email', u.email,
                'full_name', u.full_name,
                'avatar_url', u.avatar_url,
                'role', om.role,
                'joined_at', om.joined_at
            )
            ORDER BY
                CASE om.role
                    WHEN 'owner' THEN 1
                    WHEN 'admin' THEN 2
                    WHEN 'member' THEN 3
                END,
                om.joined_at ASC
        ) FILTER (WHERE u.id IS NOT NULL),
        '[]'
    ) as members
FROM public.organizations o
LEFT JOIN public.organization_members om ON om.organization_id = o.id
LEFT JOIN public.users u ON u.id = om.user_id
WHERE o.id = $1 AND o.deleted_at IS NULL
GROUP BY o.id;

-- name: OrganizationExists :one
SELECT EXISTS(
    SELECT 1 FROM public.organizations
    WHERE id = $1 AND deleted_at IS NULL
) AS exists;

-- name: OrganizationExistsBySlug :one
SELECT EXISTS(
    SELECT 1 FROM public.organizations
    WHERE slug = $1 AND deleted_at IS NULL
) AS exists;

-- name: SearchOrganizationsByName :many
SELECT * FROM public.organizations
WHERE name ILIKE $1 AND deleted_at IS NULL
ORDER BY name
LIMIT $2 OFFSET $3;

-- name: ListOrganizationsByPlan :many
SELECT * FROM public.organizations
WHERE plan = $1 AND deleted_at IS NULL
ORDER BY created_at DESC
LIMIT $2 OFFSET $3;

-- name: CountOrganizationsByPlan :one
SELECT COUNT(*) FROM public.organizations
WHERE plan = $1 AND deleted_at IS NULL;
