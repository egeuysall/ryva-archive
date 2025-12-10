-- name: GetUserByID :one
SELECT * FROM public.users
WHERE id = $1 LIMIT 1;

-- name: GetUserByEmail :one
SELECT * FROM public.users
WHERE email = $1 LIMIT 1;

-- name: CreateUser :one
INSERT INTO public.users (
    id,
    email,
    full_name,
    avatar_url
) VALUES (
    $1, $2, $3, $4
)
RETURNING *;

-- name: UpdateUser :one
UPDATE public.users
SET
    full_name = COALESCE(sqlc.narg('full_name'), full_name),
    avatar_url = COALESCE(sqlc.narg('avatar_url'), avatar_url),
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateUserProfile :one
UPDATE public.users
SET
    full_name = COALESCE(sqlc.narg('full_name'), full_name),
    avatar_url = COALESCE(sqlc.narg('avatar_url'), avatar_url),
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteUser :exec
DELETE FROM public.users
WHERE id = $1;

-- name: ListUsers :many
SELECT * FROM public.users
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountUsers :one
SELECT COUNT(*) FROM public.users;

-- name: GetUserWithOrganizations :one
SELECT
    u.*,
    COALESCE(
        json_agg(
            json_build_object(
                'organization_id', o.id,
                'organization_name', o.name,
                'organization_slug', o.slug,
                'organization_plan', o.plan,
                'user_role', om.role,
                'joined_at', om.joined_at
            )
            ORDER BY om.joined_at DESC
        ) FILTER (WHERE o.id IS NOT NULL),
        '[]'
    ) as organizations
FROM public.users u
LEFT JOIN public.organization_members om ON om.user_id = u.id
LEFT JOIN public.organizations o ON o.id = om.organization_id AND o.deleted_at IS NULL
WHERE u.id = $1
GROUP BY u.id;

-- name: SearchUsersByEmail :many
SELECT * FROM public.users
WHERE email ILIKE $1
ORDER BY email
LIMIT $2 OFFSET $3;

-- name: UserExists :one
SELECT EXISTS(
    SELECT 1 FROM public.users WHERE id = $1
) AS exists;

-- name: UserExistsByEmail :one
SELECT EXISTS(
    SELECT 1 FROM public.users WHERE email = $1
) AS exists;

-- name: CompleteOnboarding :one
UPDATE public.users
SET
    onboarding_completed = true,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: UpdateUserPreferences :one
UPDATE public.users
SET
    preferences = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: GetUserPreferences :one
SELECT preferences FROM public.users
WHERE id = $1;

-- name: ListUsersNeedingOnboarding :many
SELECT * FROM public.users
WHERE onboarding_completed = false
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;
