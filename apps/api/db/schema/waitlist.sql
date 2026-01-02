-- Waitlist domain schema
-- Waitlist table for managing user signups

CREATE TABLE public.waitlist (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT NOT NULL UNIQUE,
    name TEXT,
    referral_code TEXT UNIQUE,
    referred_by UUID REFERENCES public.waitlist(id),
    position INTEGER NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
