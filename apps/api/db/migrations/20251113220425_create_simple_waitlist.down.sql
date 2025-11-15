-- Drop trigger
DROP TRIGGER IF EXISTS update_waitlist_updated_at ON waitlist;

-- Drop policies
DROP POLICY IF EXISTS "Block all direct access to waitlist" ON waitlist;

-- Disable RLS
ALTER TABLE waitlist DISABLE ROW LEVEL SECURITY;

-- Drop indexes
DROP INDEX IF EXISTS idx_waitlist_created_at;
DROP INDEX IF EXISTS idx_waitlist_email;

-- Drop table
DROP TABLE IF EXISTS waitlist;

-- Drop function (only if no other tables use it)
DROP FUNCTION IF EXISTS update_updated_at_column();
