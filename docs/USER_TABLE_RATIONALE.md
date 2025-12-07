# User Table Design Rationale

## Why Extend Supabase `auth.users`?

### What Supabase Already Provides

The `auth.users` table in Supabase comes with:

- ✅ `id` (UUID) - User identifier
- ✅ `email` - User email address
- ✅ `phone` - User phone number
- ✅ `created_at` - Account creation timestamp
- ✅ `last_sign_in_at` - Last login timestamp
- ✅ `raw_user_meta_data` - JSONB field for display name, avatar, etc.
- ✅ Provider information (OAuth providers, magic links, etc.)

### Why We Still Need `public.users`

Despite `auth.users` having most data, we maintain `public.users` for several critical reasons:

#### 1. **Security & Access Control**

- ❌ `auth.users` requires **service role** key to query (admin-only)
- ✅ `public.users` can be queried by **client-side code** with RLS policies
- Without extension: every user lookup would need a server endpoint
- With extension: client can safely query user data with proper RLS enforcement

```typescript
// ❌ Without public.users - requires server-side code
// Client can't query auth.users directly

// ✅ With public.users - client can query safely
const { data } = await supabase.from('users').select('*').eq('id', userId).single();
```

#### 2. **Query Performance**

- ❌ `auth.users.raw_user_meta_data` is JSONB - requires parsing on every query
- ✅ Denormalized fields (`email`, `full_name`, `avatar_url`) are indexed and typed
- JOIN queries are significantly faster with normalized columns
- No JSONB parsing overhead on frequent operations

```sql
-- ❌ Slow: JSONB extraction on every query
SELECT raw_user_meta_data->>'full_name' FROM auth.users;

-- ✅ Fast: Direct column access
SELECT full_name FROM public.users;
```

#### 3. **RLS-Friendly Architecture**

- RLS policies reference `public.users` directly
- Policies can efficiently check relationships via JOINs
- `auth.uid()` maps cleanly to `public.users.id`

```sql
-- Clean RLS policy using public.users
CREATE POLICY "Users can view their own profile"
ON public.users FOR SELECT
USING (auth.uid() = id);

-- Complex joins work seamlessly
CREATE POLICY "Users can view org members"
ON public.organization_members FOR SELECT
USING (
  EXISTS (
    SELECT 1 FROM public.users u
    WHERE u.id = auth.uid()
  )
);
```

#### 4. **Application-Specific Data**

We need fields that `auth.users` doesn't provide:

- `onboarding_completed` - Track app-specific onboarding flow
- `preferences` - JSONB for app settings (theme, notifications, language)
- Future fields: feature flags, user tier, custom metadata

These are **application concerns**, not authentication concerns.

### Our Schema Design

```sql
CREATE TABLE public.users (
    id UUID PRIMARY KEY REFERENCES auth.users(id) ON DELETE CASCADE,

    -- Denormalized from auth.users for performance
    email TEXT NOT NULL UNIQUE,
    full_name TEXT,
    avatar_url TEXT,

    -- Application-specific fields
    onboarding_completed BOOLEAN NOT NULL DEFAULT false,
    preferences JSONB NOT NULL DEFAULT '{}',

    -- Timestamps
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
```

### Trade-offs

#### Denormalized Fields (email, full_name, avatar_url)

**Pros:**

- ⚡ Fast queries (no JSONB parsing)
- 📊 Easy to index and search
- 🔗 Simple JOINs
- 🎯 Type-safe with SQLc

**Cons:**

- 🔄 Data duplication (managed by triggers)
- 🛠️ Requires sync logic (handled automatically)

**Decision:** Worth it for performance and developer experience.

### Automatic Synchronization

```sql
-- Trigger auto-creates public.users when auth.users is created
CREATE TRIGGER on_auth_user_created
    AFTER INSERT ON auth.users
    FOR EACH ROW
    EXECUTE FUNCTION public.handle_new_user();

-- Trigger auto-updates updated_at
CREATE TRIGGER update_users_updated_at
    BEFORE UPDATE ON public.users
    FOR EACH ROW
    EXECUTE FUNCTION public.update_updated_at_column();
```

### When to Query Each Table

| Use Case                | Table          | Reason                                |
| ----------------------- | -------------- | ------------------------------------- |
| Client-side user lookup | `public.users` | RLS-safe, no service role needed      |
| Admin user management   | `auth.users`   | Full auth metadata, via service role  |
| User profile display    | `public.users` | Fast, denormalized, app-specific data |
| Login/auth flow         | `auth.users`   | Managed by Supabase Auth              |
| Organization members    | `public.users` | JOIN performance, RLS policies        |
| User preferences        | `public.users` | App-specific JSONB field              |

## Conclusion

**Option 1 (Minimal Extension) is optimal:**

1. ✅ Secure client-side access via RLS
2. ✅ High performance (no JSONB parsing)
3. ✅ Application-specific fields (`onboarding_completed`, `preferences`)
4. ✅ Clean, maintainable architecture
5. ✅ Denormalized fields for query optimization
6. ✅ Automatic sync via database triggers

**Not chosen:**

- ❌ **No extension:** Requires service role for all user queries (security risk)
- ❌ **Query auth.users directly:** Not accessible client-side, poor performance

## References

- [Supabase Auth Schema](https://supabase.com/docs/guides/auth/managing-user-data)
- [Row Level Security Best Practices](https://supabase.com/docs/guides/auth/row-level-security)
- [Extending Auth Users](https://supabase.com/docs/guides/auth/managing-user-data#using-triggers)
