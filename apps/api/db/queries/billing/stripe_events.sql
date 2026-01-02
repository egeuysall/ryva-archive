-- name: CreateStripeEvent :one
INSERT INTO public.stripe_events (
    stripe_event_id,
    event_type
) VALUES (
    $1, $2
) RETURNING *;

-- name: GetStripeEventByID :one
SELECT * FROM public.stripe_events
WHERE stripe_event_id = $1;

-- name: CheckStripeEventProcessed :one
SELECT EXISTS(
    SELECT 1 FROM public.stripe_events
    WHERE stripe_event_id = $1
) AS processed;

-- name: ListRecentStripeEvents :many
SELECT * FROM public.stripe_events
WHERE event_type = $1
ORDER BY processed_at DESC
LIMIT $2;

-- name: DeleteOldStripeEvents :exec
DELETE FROM public.stripe_events
WHERE processed_at < $1;
