-- Secure schema_migrations table with Row Level Security
-- This prevents anonymous users from reading migration history

-- Enable Row Level Security on schema_migrations table
ALTER TABLE schema_migrations ENABLE ROW LEVEL SECURITY;

-- Block all access for anonymous users (anon key)
-- Only service_role can read/write schema_migrations
CREATE POLICY "Block all access to schema_migrations"
    ON schema_migrations
    FOR ALL
    USING (false);

-- Add comment for documentation
COMMENT ON TABLE schema_migrations IS 'Migration tracking table - access restricted via RLS to service_role only';
