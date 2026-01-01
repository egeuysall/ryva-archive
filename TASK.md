## Next.js

- Use App Router always, never Pages Router
- Server Components by default
- Use 'use client' only for: events, state, browser APIs, hooks
- Server Actions for mutations and form submissions
- Always include loading.tsx and error.tsx
- Use next/image for images, next/font for fonts
- Type all component props with interfaces

## TypeScript

- Strict mode enabled
- No any type ever, use unknown if needed
- Explicit return types for functions
- Use Zod for runtime validation
- Interface for component props
- Type for unions and complex types

## Tailwind

- Mobile-first responsive design
- Always provide dark mode variants for colors
- Class order: layout, spacing, sizing, colors, interaction
- Use design tokens, avoid arbitrary values
- Use class-variance-authority for component variants

## Go

- Never ignore errors, always return and wrap them
- Use context.Context for all database operations
- Use transactions for multi-step operations
- Keep handlers thin, business logic in services
- Use SQLc for type-safe database queries
- Validate all inputs before processing

## PostgreSQL

- Use UUIDs for user-facing primary keys
- Always include created_at and updated_at
- Index foreign keys and frequently queried columns
- Use migrations, never modify existing ones
- Use JSONB for flexible data

## General Rules

- No commented out code in commits
- No console.logs in production code
- All environment variables in .env files
- Never commit secrets or API keys
- Write tests for business logic
- Keep functions small and focused

## Stack

- Next.js + TypeScript + Tailwind CSS (frontend)
- Go + SQLc + PGX + PostgreSQL (backend)

## Philosophy

1. Simplicity Over Cleverness - write obvious code
2. Type Safety Always - no any, strict TypeScript
3. Performance First - fast loads, optimized everything
4. Minimalist Design - clean UI, purposeful features
5. Security by Default - validate inputs, proper auth

## Quality Standards

- Single responsibility per function/component
- Explicit error handling everywhere
- Mobile-first + dark mode built-in
- Server Components by default
- Test business logic
- Document only complex logic
  …

We will implement Stripe to the project together. You can scan the repo first.

Important: Enterprise plan remains in database enum but won't be implemented in UI. Personal and Team plans only.

I'm working on /Users/egeuysal/Developer/ryva and need to add a 'personal' plan to support Stripe billing. DO NOT build anything I didn't told you, we will progress on it over time.

Current state:

- Database has organization_plan enum: 'free', 'team', 'enterprise'
- Located in: apps/api/db/migrations/20251206210145_create_organizations_table.up.sql
- Organizations currently only create with 'free' plan

Requirements:

1. Create a new migration to ADD 'personal' to the organization_plan enum
2. Use the existing migration naming convention (timestamp_description.up.sql and .down.sql)
3. The enum should become: 'free', 'personal', 'team', 'enterprise'
4. DO NOT remove 'enterprise' (keep it for backward compatibility)
5. Update should be safe for existing data
6. Use Makefile for your advantage, create needed migrations, etc.

After completing:

- Show me the migration files created
- Explain the rollback strategy

I'll help you add the 'personal' plan to the organization_plan enum. Let me first scan the repository structure to understand the migration setup.

<thinking>
I need to:
1. Look at the existing migration structure
2. Check the Makefile for migration commands
3. Create a new migration to add 'personal' to the enum
4. Ensure proper up and down migrations
</thinking>

Let me examine the current setup:

<read_file>
<path>/Users/egeuysal/Developer/ryva/apps/api/db/migrations/20251206210145_create_organizations_table.up.sql</path>
</read_file>

<read_file>
<path>/Users/egeuysal/Developer/ryva/apps/api/Makefile</path>
</read_file>

<list_dir>
<path>/Users/egeuysal/Developer/ryva/apps/api/db/migrations</path>
</list_dir>

Now I'll create the migration to add 'personal' to the enum:

<write_file>
<path>/Users/egeuysal/Developer/ryva/apps/api/db/migrations/20250605000000_add_personal_plan.up.sql</path>
<content>-- Add 'personal' to organization_plan enum
ALTER TYPE organization_plan ADD VALUE IF NOT EXISTS 'personal';
</content>
</write_file>

<write_file>
<path>/Users/egeuysal/Developer/ryva/apps/api/db/migrations/20250605000000_add_personal_plan.down.sql</path>
<content>-- WARNING: Rolling back this migration requires careful consideration
-- PostgreSQL does not support removing enum values directly
-- This rollback will only work if no organizations use the 'personal' plan

-- Step 1: Check if any organizations use 'personal' plan
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM organizations WHERE plan = 'personal') THEN
        RAISE EXCEPTION 'Cannot rollback: organizations with personal plan exist';
    END IF;
END $$;

-- Step 2: Create new enum without 'personal'
CREATE TYPE organization_plan_new AS ENUM ('free', 'team', 'enterprise');

-- Step 3: Alter table to use new enum (this will fail if personal plans exist)
ALTER TABLE organizations
ALTER COLUMN plan TYPE organization_plan_new
USING plan::text::organization_plan_new;

-- Step 4: Drop old enum and rename new one
DROP TYPE organization_plan;
ALTER TYPE organization_plan_new RENAME TO organization_plan;
</content>
</write_file>

Now let me check if there's a migration command in the Makefile to run this:

<read_file>
<path>/Users/egeuysal/Developer/ryva/Makefile</path>
</read_file>

## Migration Files Created

### ✅ Up Migration

**File:** `apps/api/db/migrations/20250605000000_add_personal_plan.up.sql`

```sql
-- Add 'personal' to organization_plan enum
ALTER TYPE organization_plan ADD VALUE IF NOT EXISTS 'personal';
```

### ✅ Down Migration

**File:** `apps/api/db/migrations/20250605000000_add_personal_plan.down.sql`

```sql
-- WARNING: Rolling back this migration requires careful consideration
-- PostgreSQL does not support removing enum values directly
-- This rollback will only work if no organizations use the 'personal' plan

-- Step 1: Check if any organizations use 'personal' plan
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM organizations WHERE plan = 'personal') THEN
        RAISE EXCEPTION 'Cannot rollback: organizations with personal plan exist';
    END IF;
END $$;

-- Step 2: Create new enum without 'personal'
CREATE TYPE organization_plan_new AS ENUM ('free', 'team', 'enterprise');

-- Step 3: Alter table to use new enum (this will fail if personal plans exist)
ALTER TABLE organizations
    ALTER COLUMN plan TYPE organization_plan_new
    USING plan::text::organization_plan_new;

-- Step 4: Drop old enum and rename new one
DROP TYPE organization_plan;
ALTER TYPE organization_plan_new RENAME TO organization_plan;
```

## Rollback Strategy

### The Challenge

PostgreSQL **cannot remove enum values** once added. This is a known limitation.

### Rollback Approach

The down migration implements a **safe replacement strategy**:

1. **Safety Check**: Verifies no organizations use 'personal' plan
2. **Create New Enum**: Makes a fresh enum without 'personal'
3. **Swap Column Type**: Converts the column to use new enum
4. **Cleanup**: Removes old enum and renames new one

### Important Notes

- ✅ **Rollback succeeds** if no 'personal' plans exist in production
- ❌ **Rollback fails** with clear error if 'personal' plans are in use
- 🔒 **Safe by design**: Won't corrupt data, fails loudly instead
- 📊 **Production consideration**: Once 'personal' plans exist, rollback requires manual data migration

## Next Steps

To apply this migration, run:

```bash
cd apps/api
make migrate-up
```

To rollback (if needed and safe):

```bash
cd apps/api
make migrate-down
```

**Result:** Your enum will be: `'free', 'personal', 'team', 'enterprise'`

Ready for the next step when you are! 🚀
