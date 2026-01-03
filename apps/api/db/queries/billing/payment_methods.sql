-- name: CreatePaymentMethod :one
INSERT INTO public.payment_methods (
    user_id,
    stripe_payment_method_id,
    type,
    last4,
    brand,
    exp_month,
    exp_year,
    is_default
) VALUES (
    $1, $2, $3, $4, $5, $6, $7, $8
) RETURNING *;

-- name: GetPaymentMethodByID :one
SELECT * FROM public.payment_methods
WHERE id = $1;

-- name: GetPaymentMethodByStripeID :one
SELECT * FROM public.payment_methods
WHERE stripe_payment_method_id = $1;

-- name: ListPaymentMethodsByUserID :many
SELECT * FROM public.payment_methods
WHERE user_id = $1
ORDER BY is_default DESC, created_at DESC;

-- name: GetUserPaymentMethods :many
SELECT * FROM public.payment_methods
WHERE user_id = $1
ORDER BY is_default DESC, created_at DESC;

-- name: GetDefaultPaymentMethod :one
SELECT * FROM public.payment_methods
WHERE user_id = $1 AND is_default = true
LIMIT 1;

-- name: SetDefaultPaymentMethod :one
UPDATE public.payment_methods
SET is_default = true
WHERE id = $1
RETURNING *;

-- name: DeletePaymentMethod :exec
DELETE FROM public.payment_methods
WHERE id = $1;

-- name: DeletePaymentMethodByStripeID :exec
DELETE FROM public.payment_methods
WHERE stripe_payment_method_id = $1;
