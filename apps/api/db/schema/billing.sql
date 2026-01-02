-- Billing domain schema
-- Subscriptions, payment methods, stripe events, and related types

CREATE TYPE public.subscription_status AS ENUM (
    'active',
    'trialing',
    'past_due',
    'canceled',
    'unpaid',
    'incomplete',
    'incomplete_expired'
);

CREATE TYPE public.payment_method_type AS ENUM (
    'card',
    'sepa_debit',
    'ideal',
    'bancontact',
    'sofort'
);

CREATE TABLE public.subscriptions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES public.organizations(id) ON DELETE CASCADE,
    stripe_subscription_id TEXT NOT NULL UNIQUE,
    stripe_customer_id TEXT NOT NULL,
    plan public.organization_plan NOT NULL,
    status public.subscription_status NOT NULL,
    current_period_start TIMESTAMPTZ NOT NULL,
    current_period_end TIMESTAMPTZ NOT NULL,
    cancel_at_period_end BOOLEAN NOT NULL DEFAULT false,
    canceled_at TIMESTAMPTZ,
    trial_start TIMESTAMPTZ,
    trial_end TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT valid_period CHECK (current_period_end > current_period_start),
    CONSTRAINT valid_trial CHECK (
        (trial_start IS NULL AND trial_end IS NULL) OR
        (trial_start IS NOT NULL AND trial_end IS NOT NULL AND trial_end > trial_start)
    ),
    CONSTRAINT canceled_fields CHECK (
        (status = 'canceled' AND canceled_at IS NOT NULL) OR
        (status != 'canceled')
    )
);

CREATE TABLE public.payment_methods (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES auth.users(id) ON DELETE CASCADE,
    stripe_payment_method_id TEXT NOT NULL UNIQUE,
    type public.payment_method_type NOT NULL,
    last4 TEXT NOT NULL,
    brand TEXT,
    exp_month INTEGER,
    exp_year INTEGER,
    is_default BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT valid_exp_month CHECK (exp_month >= 1 AND exp_month <= 12),
    CONSTRAINT valid_exp_year CHECK (exp_year >= EXTRACT(YEAR FROM NOW())),
    CONSTRAINT last4_format CHECK (LENGTH(last4) = 4 AND last4 ~ '^[0-9]+$'),
    CONSTRAINT card_fields CHECK (
        (type = 'card' AND brand IS NOT NULL AND exp_month IS NOT NULL AND exp_year IS NOT NULL) OR
        (type != 'card')
    )
);

CREATE TABLE public.stripe_events (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    stripe_event_id TEXT NOT NULL UNIQUE,
    event_type TEXT NOT NULL,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
