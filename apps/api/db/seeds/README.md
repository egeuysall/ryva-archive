# Database Seeds

This directory contains SQL files to seed the database with initial data.

## Usage

Seeds are applied manually after running migrations. They should be idempotent (safe to run multiple times).

### Apply All Seeds

```bash
# Connect to your database and run:
psql $DATABASE_URL -f apps/api/db/seeds/reserved_subdomains.sql
```

Or programmatically in your application startup (recommended for production):

```go
func seedDatabase(ctx context.Context, db *pgxpool.Pool) error {
    seedFiles := []string{
        "apps/api/db/seeds/reserved_subdomains.sql",
    }

    for _, file := range seedFiles {
        content, err := os.ReadFile(file)
        if err != nil {
            return err
        }

        if _, err := db.Exec(ctx, string(content)); err != nil {
            return err
        }
    }

    return nil
}
```

## Seed Files

### reserved_subdomains.sql

Seeds the `reserved_subdomains` table with common reserved/blocked subdomains.

- **When to run**: After initial migration or when adding new reserved subdomains
- **Safe to re-run**: Yes (uses `ON CONFLICT DO NOTHING`)
- **Production**: Should be applied before launch

**Contains**:

- System subdomains (api, www, app, admin)
- Service subdomains (mail, auth, billing)
- Infrastructure subdomains (cdn, static, monitoring)
- Development subdomains (dev, staging, test)
- Common service names (github, docker, kubernetes)

## Adding New Seeds

1. Create a new `.sql` file in this directory
2. Use `ON CONFLICT` clauses to make it idempotent
3. Document it in this README
4. Update the application seed logic if needed

## Notes

- Seeds should NOT be run via migrations
- Migrations are structural changes, seeds are data
- Keep seeds idempotent using `ON CONFLICT DO NOTHING` or similar
- Test seeds against a clean database before deploying
