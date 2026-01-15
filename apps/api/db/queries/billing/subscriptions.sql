-- name: CreateSubscription :one
INSERT INTO public.subscriptions (
    organization_id,
    stripe_subscription_id,
    stripe_customer_id,
    plan,
    status,
    current_period_start,
    current_period_end,
    cancel_at_period_end,
    trial_start,
    trial_end
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
) RETURNING *;

-- name: GetSubscriptionByID :one
SELECT * FROM public.subscriptions
WHERE id = $1
LIMIT 1;

-- name: GetSubscriptionByOrganizationID :one
SELECT * FROM public.subscriptions
WHERE organization_id = $1
ORDER BY created_at DESC
LIMIT 1;

-- name: GetSubscriptionByStripeID :one
SELECT * FROM public.subscriptions
WHERE stripe_subscription_id = $1
LIMIT 1;

-- name: UpdateSubscriptionStatus :one
UPDATE public.subscriptions
SET
    status = $2,
    updated_at = NOW()
WHERE stripe_subscription_id = $1
RETURNING *;

-- name: UpdateSubscriptionPeriod :one
UPDATE public.subscriptions
SET
    current_period_start = $2,
    current_period_end = $3,
    updated_at = NOW()
WHERE stripe_subscription_id = $1
RETURNING *;

-- name: UpdateSubscriptionPlan :one
UPDATE public.subscriptions
SET
    plan = $2,
    updated_at = NOW()
WHERE stripe_subscription_id = $1
RETURNING *;

-- name: CancelSubscription :one
UPDATE public.subscriptions
SET
    cancel_at_period_end = true,
    updated_at = NOW()
WHERE stripe_subscription_id = $1
RETURNING *;

-- name: ListActiveSubscriptions :many
SELECT * FROM public.subscriptions
WHERE status IN ('active', 'trialing')
ORDER BY created_at DESC;

-- name: ListExpiringSubscriptions :many
SELECT * FROM public.subscriptions
WHERE status = 'active'
  AND current_period_end <= $1
ORDER BY current_period_end ASC;
