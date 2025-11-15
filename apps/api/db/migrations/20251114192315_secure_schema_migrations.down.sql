-- Reverse RLS security on schema_migrations table

-- Drop the RLS policy
DROP POLICY IF EXISTS "Block all access to schema_migrations" ON schema_migrations;

-- Disable Row Level Security
ALTER TABLE schema_migrations DISABLE ROW LEVEL SECURITY;

-- Remove comment
COMMENT ON TABLE schema_migrations IS NULL;
