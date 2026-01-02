-- Drop triggers
DROP TRIGGER IF EXISTS ensure_single_default_payment_method_trigger ON public.payment_methods;
DROP TRIGGER IF EXISTS update_subscriptions_updated_at ON public.subscriptions;

-- Drop functions
DROP FUNCTION IF EXISTS public.ensure_single_default_payment_method();

-- Drop indexes for stripe_events
DROP INDEX IF EXISTS public.idx_stripe_events_processed_at;
DROP INDEX IF EXISTS public.idx_stripe_events_event_type;
DROP INDEX IF EXISTS public.idx_stripe_events_stripe_event_id;

-- Drop indexes for payment_methods
DROP INDEX IF EXISTS public.idx_payment_methods_is_default;
DROP INDEX IF EXISTS public.idx_payment_methods_stripe_payment_method_id;
DROP INDEX IF EXISTS public.idx_payment_methods_user_id;

-- Drop indexes for subscriptions
DROP INDEX IF EXISTS public.idx_subscriptions_current_period_end;
DROP INDEX IF EXISTS public.idx_subscriptions_status;
DROP INDEX IF EXISTS public.idx_subscriptions_stripe_customer_id;
DROP INDEX IF EXISTS public.idx_subscriptions_stripe_subscription_id;
DROP INDEX IF EXISTS public.idx_subscriptions_organization_id;

-- Drop tables
DROP TABLE IF EXISTS public.stripe_events CASCADE;
DROP TABLE IF EXISTS public.payment_methods CASCADE;
DROP TABLE IF EXISTS public.subscriptions CASCADE;

-- Drop enums
DROP TYPE IF EXISTS public.payment_method_type;
DROP TYPE IF EXISTS public.subscription_status;
