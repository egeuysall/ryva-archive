# Database Migrations

Migrations are automatically applied when the API starts.

## Creating a Migration

```bash
# From project root
make db-create-migration name=create_users_table
```

This creates two files:

- `YYYYMMDDHHMMSS_create_users_table.up.sql` - Applied when migrating forward
- `YYYYMMDDHHMMSS_create_users_table.down.sql` - Applied when rolling back

## Migration Files

Files are applied in timestamp order. Example:

```sql
-- 20250102150405_create_users_table.up.sql
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email TEXT UNIQUE NOT NULL,
    created_at TIMESTAMPTZ DEFAULT NOW()
);
```

```sql
-- 20250102150405_create_users_table.down.sql
DROP TABLE users;
```

## How It Works

1. API starts up
2. Connects to database
3. Checks which migrations have been applied (stored in `schema_migrations` table)
4. Applies any pending migrations in order
5. Starts the HTTP server

If a migration fails, the API won't start and you'll see an error in the logs.

## Tips

- Test migrations locally before deploying
- Keep migrations small and focused
- Migrations are transactional (all or nothing)
- Never edit applied migrations - create new ones instead
