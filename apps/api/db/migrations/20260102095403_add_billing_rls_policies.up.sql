-- Enable Row Level Security on billing tables
ALTER TABLE public.subscriptions ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.payment_methods ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.stripe_events ENABLE ROW LEVEL SECURITY;

-- ============================================================================
-- SUBSCRIPTIONS TABLE POLICIES
-- ============================================================================

-- Members can view subscriptions for their organizations
CREATE POLICY "Members can view org subscriptions"
    ON public.subscriptions
    FOR SELECT
    USING (
        EXISTS (
            SELECT 1 FROM public.organization_members
            WHERE organization_id = subscriptions.organization_id
              AND user_id = auth.uid()
        )
    );

-- Only service role can create subscriptions (Stripe webhooks)
CREATE POLICY "Service role can create subscriptions"
    ON public.subscriptions
    FOR INSERT
    WITH CHECK (auth.jwt()->>'role' = 'service_role');

-- Only service role can update subscriptions (Stripe webhooks)
CREATE POLICY "Service role can update subscriptions"
    ON public.subscriptions
    FOR UPDATE
    USING (auth.jwt()->>'role' = 'service_role')
    WITH CHECK (auth.jwt()->>'role' = 'service_role');

-- Only service role can delete subscriptions (cleanup operations)
CREATE POLICY "Service role can delete subscriptions"
    ON public.subscriptions
    FOR DELETE
    USING (auth.jwt()->>'role' = 'service_role');

-- Service role has full access to subscriptions
CREATE POLICY "Service role has full access to subscriptions"
    ON public.subscriptions
    FOR ALL
    USING (auth.jwt()->>'role' = 'service_role')
    WITH CHECK (auth.jwt()->>'role' = 'service_role');

-- ============================================================================
-- PAYMENT_METHODS TABLE POLICIES
-- ============================================================================

-- Users can view their own payment methods
CREATE POLICY "Users can view own payment methods"
    ON public.payment_methods
    FOR SELECT
    USING (user_id = auth.uid());

-- Only service role can create payment methods (Stripe webhooks)
CREATE POLICY "Service role can create payment methods"
    ON public.payment_methods
    FOR INSERT
    WITH CHECK (auth.jwt()->>'role' = 'service_role');

-- Only service role can update payment methods (Stripe webhooks)
CREATE POLICY "Service role can update payment methods"
    ON public.payment_methods
    FOR UPDATE
    USING (auth.jwt()->>'role' = 'service_role')
    WITH CHECK (auth.jwt()->>'role' = 'service_role');

-- Only service role can delete payment methods
CREATE POLICY "Service role can delete payment methods"
    ON public.payment_methods
    FOR DELETE
    USING (auth.jwt()->>'role' = 'service_role');

-- Service role has full access to payment methods
CREATE POLICY "Service role has full access to payment methods"
    ON public.payment_methods
    FOR ALL
    USING (auth.jwt()->>'role' = 'service_role')
    WITH CHECK (auth.jwt()->>'role' = 'service_role');

-- ============================================================================
-- STRIPE_EVENTS TABLE POLICIES
-- ============================================================================

-- Only service role can access stripe events (webhook processing)
CREATE POLICY "Service role has full access to stripe events"
    ON public.stripe_events
    FOR ALL
    USING (auth.jwt()->>'role' = 'service_role')
    WITH CHECK (auth.jwt()->>'role' = 'service_role');

-- ============================================================================
-- FIX SEARCH_PATH SECURITY ISSUE
-- ============================================================================

-- Drop the trigger first before modifying the function
DROP TRIGGER IF EXISTS ensure_single_default_payment_method_trigger ON public.payment_methods;

-- Recreate the function with secure search_path
DROP FUNCTION IF EXISTS public.ensure_single_default_payment_method();

CREATE OR REPLACE FUNCTION public.ensure_single_default_payment_method()
RETURNS TRIGGER
LANGUAGE plpgsql
SECURITY DEFINER
SET search_path = public, pg_temp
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

-- ============================================================================
-- POLICY COMMENTS
-- ============================================================================

COMMENT ON POLICY "Members can view org subscriptions" ON public.subscriptions
    IS 'Organization members can view their organization subscription details';

COMMENT ON POLICY "Service role can create subscriptions" ON public.subscriptions
    IS 'Only backend service can create subscriptions via Stripe webhooks';

COMMENT ON POLICY "Service role can update subscriptions" ON public.subscriptions
    IS 'Only backend service can update subscriptions via Stripe webhooks';

COMMENT ON POLICY "Service role can delete subscriptions" ON public.subscriptions
    IS 'Only backend service can delete subscriptions during cleanup';

COMMENT ON POLICY "Users can view own payment methods" ON public.payment_methods
    IS 'Users can only view their own payment method details';

COMMENT ON POLICY "Service role can create payment methods" ON public.payment_methods
    IS 'Only backend service can create payment methods via Stripe webhooks';

COMMENT ON POLICY "Service role can update payment methods" ON public.payment_methods
    IS 'Only backend service can update payment methods via Stripe webhooks';

COMMENT ON POLICY "Service role can delete payment methods" ON public.payment_methods
    IS 'Only backend service can delete payment methods';

COMMENT ON POLICY "Service role has full access to stripe events" ON public.stripe_events
    IS 'Only backend service can access webhook event log for deduplication';

COMMENT ON FUNCTION public.ensure_single_default_payment_method()
    IS 'Ensures only one payment method per user is marked as default. Search path secured to prevent SQL injection.';
