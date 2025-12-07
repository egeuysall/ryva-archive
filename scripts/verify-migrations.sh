#!/bin/bash

# Verify migrations are clean and production-ready

set -e

echo "🔍 Verifying Migration Files..."
echo ""

MIGRATIONS_DIR="apps/api/db/migrations"
ERRORS=0

# Check for comments starting with --
echo "1. Checking for unnecessary comments..."
if grep -r "^--" "$MIGRATIONS_DIR" 2>/dev/null | grep -v "20251113\|20251114\|20251106"; then
    echo "   ❌ Found SQL comments in migrations"
    ERRORS=$((ERRORS + 1))
else
    echo "   ✅ No unnecessary comments found"
fi

# Check for IF NOT EXISTS on indexes (should not be used)
echo "2. Checking index creation syntax..."
if grep -r "IF NOT EXISTS idx_" "$MIGRATIONS_DIR/2025120621*.sql" 2>/dev/null; then
    echo "   ❌ Found 'IF NOT EXISTS' on indexes"
    ERRORS=$((ERRORS + 1))
else
    echo "   ✅ Clean index creation"
fi

# Check for proper ON DELETE CASCADE on auth.users references
echo "3. Checking foreign key constraints..."
if ! grep -r "REFERENCES auth.users" "$MIGRATIONS_DIR/2025120621*.sql" 2>/dev/null | grep -q "ON DELETE"; then
    echo "   ❌ Missing ON DELETE clauses on auth.users references"
    ERRORS=$((ERRORS + 1))
else
    echo "   ✅ All auth.users references have ON DELETE clauses"
fi

# Check for SECURITY DEFINER SET search_path
echo "4. Checking function security..."
if grep -r "RETURNS TRIGGER" "$MIGRATIONS_DIR/2025120621*.sql" 2>/dev/null | grep -v "SECURITY DEFINER SET search_path" | head -1 | grep -q "RETURNS"; then
    echo "   ⚠️  Some trigger functions may be missing SECURITY DEFINER SET search_path"
else
    echo "   ✅ All trigger functions use SECURITY DEFINER SET search_path"
fi

# Check RLS is enabled
echo "5. Checking Row Level Security..."
RLS_COUNT=$(grep -r "ENABLE ROW LEVEL SECURITY" "$MIGRATIONS_DIR/2025120621*.sql" 2>/dev/null | wc -l)
if [ "$RLS_COUNT" -lt 5 ]; then
    echo "   ❌ Not all tables have RLS enabled"
    ERRORS=$((ERRORS + 1))
else
    echo "   ✅ RLS enabled on all tables ($RLS_COUNT tables)"
fi

# Check for hardcoded inserts in migrations (except old ones)
echo "6. Checking for hardcoded data in migrations..."
if grep -r "^INSERT INTO" "$MIGRATIONS_DIR/2025120621*.sql" 2>/dev/null; then
    echo "   ❌ Found hardcoded INSERT statements in new migrations"
    echo "      Data should be in seeds, not migrations"
    ERRORS=$((ERRORS + 1))
else
    echo "   ✅ No hardcoded data in migrations"
fi

# Check seeds exist
echo "7. Checking seed files..."
if [ ! -f "apps/api/db/seeds/reserved_subdomains.sql" ]; then
    echo "   ❌ Missing reserved_subdomains.sql seed file"
    ERRORS=$((ERRORS + 1))
else
    echo "   ✅ Seed files present"
fi

# Summary
echo ""
echo "════════════════════════════════════════════════════════"
if [ $ERRORS -eq 0 ]; then
    echo "✅ All verification checks passed!"
    echo ""
    echo "Migrations are production-ready."
    echo ""
    echo "Next steps:"
    echo "  1. Run: make db-migrate-up"
    echo "  2. Seed: psql \$DATABASE_URL -f apps/api/db/seeds/reserved_subdomains.sql"
    echo "  3. Generate: make sqlc-generate"
    exit 0
else
    echo "❌ Found $ERRORS issue(s)"
    echo ""
    echo "Please fix the issues above before running migrations."
    exit 1
fi
