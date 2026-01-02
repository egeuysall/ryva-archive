-- Drop stripe_events policies
DROP POLICY IF EXISTS "Service role can manage stripe events" ON public.stripe_events;
DROP POLICY IF EXISTS "Service role has full access to stripe events" ON public.stripe_events;

-- Drop payment_methods policies
DROP POLICY IF EXISTS "Service role can manage payment methods" ON public.payment_methods;
DROP POLICY IF EXISTS "Service role has full access to payment methods" ON public.payment_methods;
DROP POLICY IF EXISTS "Service role can delete payment methods" ON public.payment_methods;
DROP POLICY IF EXISTS "Service role can update payment methods" ON public.payment_methods;
DROP POLICY IF EXISTS "Service role can create payment methods" ON public.payment_methods;
DROP POLICY IF EXISTS "Users can view own payment methods" ON public.payment_methods;

-- Drop subscriptions policies
DROP POLICY IF EXISTS "Service role can manage subscriptions" ON public.subscriptions;
DROP POLICY IF EXISTS "Service role has full access to subscriptions" ON public.subscriptions;
DROP POLICY IF EXISTS "Service role can delete subscriptions" ON public.subscriptions;
DROP POLICY IF EXISTS "Service role can update subscriptions" ON public.subscriptions;
DROP POLICY IF EXISTS "Service role can create subscriptions" ON public.subscriptions;
DROP POLICY IF EXISTS "Members can view org subscriptions" ON public.subscriptions;

-- Disable Row Level Security on billing tables
ALTER TABLE public.stripe_events DISABLE ROW LEVEL SECURITY;
ALTER TABLE public.payment_methods DISABLE ROW LEVEL SECURITY;
ALTER TABLE public.subscriptions DISABLE ROW LEVEL SECURITY;

-- Drop the trigger first before dropping the function
DROP TRIGGER IF EXISTS ensure_single_default_payment_method_trigger ON public.payment_methods;

-- Now drop and recreate the function without secure search_path
DROP FUNCTION IF EXISTS public.ensure_single_default_payment_method();

CREATE OR REPLACE FUNCTION public.ensure_single_default_payment_method()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    IF NEW.is_default = true THEN
        UPDATE public.payment_methods
        SET is_default = false
        WHERE user_id = NEW.user_id
          AND id != NEW.id
          AND is_default = true;
    END IF;
    RETURN NEW;
END;
$$;

-- Recreate the trigger
CREATE TRIGGER ensure_single_default_payment_method_trigger
    BEFORE INSERT OR UPDATE ON public.payment_methods
    FOR EACH ROW
    WHEN (NEW.is_default = true)
    EXECUTE FUNCTION public.ensure_single_default_payment_method();
