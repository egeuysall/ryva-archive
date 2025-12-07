# Authentication & Multi-Tenant Architecture

Complete documentation for Ryva's authentication system with Row-Level Security (RLS) policies and multi-tenant subdomain support.

## Table of Contents

- [Overview](#overview)
- [Database Schema](#database-schema)
- [RLS Policies](#rls-policies)
- [Subdomain Strategy](#subdomain-strategy)
- [Authentication Flow](#authentication-flow)
- [Implementation Guide](#implementation-guide)
- [Testing](#testing)
- [Security Considerations](#security-considerations)

## Overview

Ryva uses a **multi-tenant architecture** with Supabase Auth and PostgreSQL Row-Level Security (RLS) to provide:

- 🔐 Secure authentication via Supabase
- 🏢 Organization-based multi-tenancy
- 🌐 Custom subdomains for team/enterprise plans
- 🔒 Row-level data isolation
- 👥 Role-based access control (RBAC)
- 📧 Team invitation system

### Architecture Principles

1. **Security First**: RLS policies enforce data isolation at the database level
2. **Type Safety**: SQLc generates type-safe Go code from SQL queries
3. **Supabase Integration**: Extends `auth.users` with custom profile data
4. **Plan-Based Features**: Subdomains only available for team/enterprise plans
5. **Minimal Privileges**: Users can only access data they own or have been granted access to

## Database Schema

### Entity Relationship Diagram

```
┌─────────────┐
│ auth.users  │ (Supabase)
└──────┬──────┘
       │
       │ 1:1
       │
┌──────▼──────────┐
│ public.users    │ (Extended Profile)
│ ─────────────── │
│ • id (PK, FK)   │
│ • email         │
│ • full_name     │
│ • avatar_url    │
└─────────────────┘
       │
       │ 1:N
       │
┌──────▼──────────────────┐
│ organization_members    │ (Junction Table)
│ ─────────────────────── │
│ • id (PK)               │
│ • organization_id (FK)  │────┐
│ • user_id (FK)          │    │
│ • role (enum)           │    │
│ • invited_by (FK)       │    │
└─────────────────────────┘    │
                               │ N:1
                               │
                    ┌──────────▼──────────┐
                    │ organizations       │
                    │ ─────────────────── │
                    │ • id (PK)           │
                    │ • name              │
                    │ • slug (subdomain)  │
                    │ • plan (enum)       │
                    │ • settings (JSONB)  │
                    │ • created_by (FK)   │
                    │ • deleted_at        │
                    └─────────┬───────────┘
                              │
                              │ 1:N
                              │
                    ┌─────────▼───────────┐
                    │ invitations         │
                    │ ─────────────────── │
                    │ • id (PK)           │
                    │ • organization_id   │
                    │ • email             │
                    │ • role              │
                    │ • token (UUID)      │
                    │ • status (enum)     │
                    │ • expires_at        │
                    └─────────────────────┘
```

### Tables

#### `public.users`

Extended user profiles linked to Supabase `auth.users`.

**Why extend auth.users?**

- Supabase `auth.users` already contains: id, email, phone, created_at, last_sign_in_at, raw_user_meta_data
- We extend it for: performance (denormalized fields), RLS-friendly queries, and app-specific data
- Client-side code can safely query `public.users` with RLS (no service role needed)

| Column               | Type        | Description                         |
| -------------------- | ----------- | ----------------------------------- |
| id                   | UUID (PK)   | References `auth.users(id)`         |
| email                | TEXT        | User email (denormalized, unique)   |
| full_name            | TEXT        | User's full name (from metadata)    |
| avatar_url           | TEXT        | Profile picture URL (from metadata) |
| onboarding_completed | BOOLEAN     | Has user finished onboarding?       |
| preferences          | JSONB       | App settings (theme, notifications) |
| created_at           | TIMESTAMPTZ | Account creation timestamp          |
| updated_at           | TIMESTAMPTZ | Last update timestamp               |

**Denormalized Fields (from `auth.users`):**

- `email`, `full_name`, `avatar_url` - synced from `auth.users.raw_user_meta_data` for query performance

**Application-Specific Fields:**

- `onboarding_completed` - tracks onboarding flow completion
- `preferences` - flexible JSONB for user settings

**Triggers:**

- Automatically created when `auth.users` entry is created
- `updated_at` auto-updated on changes

#### `public.organizations`

Organizations/tenants with optional subdomain support.

| Column     | Type              | Description                              |
| ---------- | ----------------- | ---------------------------------------- |
| id         | UUID (PK)         | Organization ID                          |
| name       | TEXT              | Organization name                        |
| slug       | TEXT (UNIQUE)     | Subdomain slug (nullable)                |
| plan       | organization_plan | Subscription plan (free/team/enterprise) |
| settings   | JSONB             | Organization settings                    |
| created_by | UUID (FK)         | Creator user ID                          |
| created_at | TIMESTAMPTZ       | Creation timestamp                       |
| updated_at | TIMESTAMPTZ       | Last update timestamp                    |
| deleted_at | TIMESTAMPTZ       | Soft delete timestamp                    |

**Constraints:**

- `slug` must match pattern: `^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$` (3-63 chars)
- `slug` required for team/enterprise plans, null for free plan
- `slug` cannot be reserved subdomain

**Triggers:**

- Creator automatically added as owner via `organization_members`
- `updated_at` auto-updated on changes

#### `public.organization_members`

Junction table linking users to organizations with roles.

| Column          | Type              | Description               |
| --------------- | ----------------- | ------------------------- |
| id              | UUID (PK)         | Member ID                 |
| organization_id | UUID (FK)         | Organization ID           |
| user_id         | UUID (FK)         | User ID                   |
| role            | organization_role | Role (owner/admin/member) |
| invited_by      | UUID (FK)         | Inviter user ID           |
| joined_at       | TIMESTAMPTZ       | Join timestamp            |
| created_at      | TIMESTAMPTZ       | Record creation timestamp |
| updated_at      | TIMESTAMPTZ       | Last update timestamp     |

**Constraints:**

- Unique combination of `(organization_id, user_id)`
- Cannot remove last owner (enforced by trigger)

**Roles:**

- `owner`: Full access, can delete org, manage all members
- `admin`: Manage members, settings (cannot delete org)
- `member`: Basic access to organization resources

#### `public.invitations`

Pending team member invitations.

| Column          | Type              | Description                      |
| --------------- | ----------------- | -------------------------------- |
| id              | UUID (PK)         | Invitation ID                    |
| organization_id | UUID (FK)         | Organization ID                  |
| email           | TEXT              | Invitee email                    |
| role            | organization_role | Role to grant                    |
| token           | UUID (UNIQUE)     | Invitation token for link        |
| status          | invitation_status | pending/accepted/expired/revoked |
| invited_by      | UUID (FK)         | Inviter user ID                  |
| accepted_by     | UUID (FK)         | Acceptor user ID (nullable)      |
| expires_at      | TIMESTAMPTZ       | Expiration timestamp             |
| accepted_at     | TIMESTAMPTZ       | Acceptance timestamp (nullable)  |
| revoked_at      | TIMESTAMPTZ       | Revocation timestamp (nullable)  |
| created_at      | TIMESTAMPTZ       | Creation timestamp               |
| updated_at      | TIMESTAMPTZ       | Last update timestamp            |

**Constraints:**

- Unique pending invitation per `(organization_id, email)`
- Cannot invite existing members (enforced by trigger)
- `expires_at` must be after `created_at`

#### `public.reserved_subdomains`

List of blocked/reserved subdomain slugs.

| Column     | Type        | Description        |
| ---------- | ----------- | ------------------ |
| subdomain  | TEXT (PK)   | Reserved subdomain |
| reason     | TEXT        | Why it's reserved  |
| created_at | TIMESTAMPTZ | Creation timestamp |

**Pre-populated with:**

```
api, www, app, admin, dashboard, billing, docs, status, blog,
cdn, static, assets, dev, staging, prod, test, demo, support,
help, feedback, analytics, metrics, monitoring, sentry, etc.
```

### Enums

```sql
-- Subscription plans
CREATE TYPE organization_plan AS ENUM ('free', 'team', 'enterprise');

-- User roles in organizations
CREATE TYPE organization_role AS ENUM ('owner', 'admin', 'member');

-- Invitation statuses
CREATE TYPE invitation_status AS ENUM ('pending', 'accepted', 'expired', 'revoked');
```

## RLS Policies

All tables have Row-Level Security enabled with fine-grained policies.

### Policy Strategy

1. **Users can only see their own data** or data from organizations they belong to
2. **Service role bypasses RLS** for internal operations (triggers, functions)
3. **Role-based permissions** for modifying organization data
4. **Explicit grants** - no implicit access

### Users Table Policies

| Policy Name                         | Operation | Description                         |
| ----------------------------------- | --------- | ----------------------------------- |
| Users can view own profile          | SELECT    | Users see their own profile         |
| Users can update own profile        | UPDATE    | Users update their own profile      |
| Users can view org members profiles | SELECT    | View profiles of org co-members     |
| Service role has full access        | ALL       | Service role for triggers/functions |

### Organizations Table Policies

| Policy Name                         | Operation | Description                           |
| ----------------------------------- | --------- | ------------------------------------- |
| Users can view their organizations  | SELECT    | View orgs where user is member        |
| Authenticated users can create orgs | INSERT    | Any authenticated user can create org |
| Owners can update organizations     | UPDATE    | Only owners can update org            |
| Owners can delete organizations     | UPDATE    | Only owners can soft delete org       |
| Service role has full access        | ALL       | Service role for internal ops         |

### Organization Members Table Policies

| Policy Name                    | Operation | Description                             |
| ------------------------------ | --------- | --------------------------------------- |
| Members can view org members   | SELECT    | View all members in your organizations  |
| Users can view own memberships | SELECT    | View your own membership records        |
| Admins can add members         | INSERT    | Owners/admins invite new members        |
| Admins can update member roles | UPDATE    | Owners/admins change roles (not own)    |
| Admins can remove members      | DELETE    | Owners/admins remove members (not self) |
| Users can leave organizations  | DELETE    | Users can remove themselves             |
| Service role has full access   | ALL       | Service role for triggers               |

### Invitations Table Policies

| Policy Name                        | Operation | Description                           |
| ---------------------------------- | --------- | ------------------------------------- |
| Members can view org invitations   | SELECT    | View invitations for your org         |
| Users can view their invitations   | SELECT    | View invitations sent to your email   |
| Admins can create invitations      | INSERT    | Owners/admins can invite new members  |
| Admins can update invitations      | UPDATE    | Owners/admins can revoke invitations  |
| Users can accept their invitations | UPDATE    | Accept invitations sent to your email |
| Admins can delete invitations      | DELETE    | Owners/admins can delete invitations  |
| Service role has full access       | ALL       | Service role for internal ops         |

## Subdomain Strategy

### Subdomain Format

```
<slug>.ryva.dev
```

### Validation Rules

1. **Length**: 3-63 characters
2. **Format**: Lowercase alphanumeric + hyphens
3. **Pattern**: `^[a-z0-9][a-z0-9-]{1,61}[a-z0-9]$`
4. **Cannot start/end with hyphen**
5. **Must be unique** across all organizations
6. **Cannot be reserved**

### Reserved Subdomains

```
api, www, app, admin, mail, ftp, smtp, dashboard, billing,
docs, status, blog, cdn, static, assets, dev, staging, prod,
test, demo, support, help, feedback, analytics, metrics,
monitoring, sentry, gitlab, github, bitbucket, docker,
kubernetes, k8s, jenkins, ci, cd
```

### Plan-Based Access

| Plan       | Subdomain | Example                   |
| ---------- | --------- | ------------------------- |
| Free       | ❌ None   | Users access via main app |
| Team       | ✅ Custom | `acme.ryva.dev`           |
| Enterprise | ✅ Custom | `apple.ryva.dev`          |

### Request Flow

```
1. Request arrives: https://apple.ryva.dev/api/...
2. Middleware extracts subdomain: "apple"
3. Validate subdomain is not reserved
4. Look up organization by slug: "apple"
5. Add organization context to request
6. Use in auth middleware to verify user membership
7. Set current org in request context
8. RLS policies auto-filter queries
```

## Authentication Flow

### Sign Up Flow

```mermaid
sequenceDiagram
    participant U as User
    participant F as Frontend
    participant S as Supabase
    participant D as Database

    U->>F: Sign up with email/password
    F->>S: auth.signUp()
    S->>D: Insert into auth.users
    D->>D: Trigger: create public.users record
    S->>F: Return JWT token
    F->>U: Redirect to app
```

### Login Flow

```mermaid
sequenceDiagram
    participant U as User
    participant F as Frontend
    participant S as Supabase
    participant A as API

    U->>F: Login with email/password
    F->>S: auth.signInWithPassword()
    S->>F: Return JWT token
    F->>F: Store token in localStorage
    F->>A: API request with Authorization header
    A->>A: Validate JWT via Supabase
    A->>A: Load user + organizations
    A->>F: Return data
```

### Protected Request Flow

```mermaid
sequenceDiagram
    participant F as Frontend
    participant AM as Auth Middleware
    participant TM as Tenant Middleware
    participant H as Handler
    participant D as Database

    F->>AM: Request with JWT token
    AM->>AM: Verify JWT with Supabase
    AM->>AM: Extract user_id from JWT
    AM->>D: Load user profile
    AM->>TM: Add user to context
    TM->>TM: Extract subdomain from Host
    TM->>D: Load organization by slug
    TM->>H: Add org to context
    H->>D: Query with user context
    D->>D: RLS filters by org membership
    D->>H: Return filtered data
    H->>F: Response
```

## Implementation Guide

### Step 1: Run Migrations

```bash
# View current migration status
make db-migrate-status

# Run all pending migrations
make db-migrate-up

# If needed, rollback
make db-migrate-down
```

Migrations run in this order:

1. `create_users_table` - User profiles
2. `create_organizations_table` - Organizations + reserved subdomains
3. `create_organization_members_table` - Memberships + roles
4. `create_invitations_table` - Team invitations
5. `create_helper_functions` - Utility functions
6. `create_rls_policies` - Security policies

### Step 2: Generate SQLc Code

```bash
# Generate type-safe Go code from SQL queries
make sqlc-generate

# Verify SQL is valid
make sqlc-verify
```

This generates:

- `internal/db/auth/` - User queries
- `internal/db/organizations/` - Organization, member, invitation queries

### Step 3: Implement Go Modules

Create modules following the existing pattern:

```
apps/api/internal/modules/
├── auth/
│   ├── handler.go       # HTTP handlers (login, logout, me, refresh)
│   ├── service.go       # Business logic
│   ├── repository.go    # Database operations
│   ├── models.go        # Domain models
│   ├── dto.go           # Request/response DTOs
│   └── middleware.go    # Auth middleware
└── organizations/
    ├── handler.go       # CRUD, members, invites
    ├── service.go       # Business logic
    ├── repository.go    # Database operations
    ├── models.go        # Domain models
    └── dto.go           # Request/response DTOs
```

### Step 4: Implement Shared Utilities

```
apps/api/internal/shared/
├── auth/
│   ├── supabase.go      # Supabase client wrapper
│   ├── jwt.go           # JWT validation
│   └── context.go       # Auth context helpers
└── tenant/
    ├── extractor.go     # Extract subdomain from request
    ├── validator.go     # Validate subdomain
    └── middleware.go    # Tenant middleware
```

### Step 5: Write Tests

Follow the testing pattern:

```
apps/api/tests/
├── unit/
│   ├── auth/            # Unit tests for auth module
│   └── organizations/   # Unit tests for orgs module
├── integration/
│   ├── auth/            # Integration tests
│   └── organizations/   # Integration tests
└── e2e/
    └── auth_flow_test.go # End-to-end auth flows
```

Also add tests within modules:

```
apps/api/internal/modules/
├── auth/
│   ├── handler_test.go
│   ├── service_test.go
│   └── repository_test.go
└── organizations/
    ├── handler_test.go
    ├── service_test.go
    └── repository_test.go
```

### Step 6: Update main.go

```go
// Initialize auth module
authRepo := auth.NewRepository(dbPool)
authService := auth.NewService(authRepo, supabaseClient)
authHandler := auth.NewHandler(authService)

// Initialize organizations module
orgsRepo := organizations.NewRepository(dbPool)
orgsService := organizations.NewService(orgsRepo)
orgsHandler := organizations.NewHandler(orgsService)

// Create router with all handlers
r := router.New(
    middleware.Config{
        AllowedOrigins: getAllowedOrigins(),
        IsDevelopment:  getEnvironment() == "development",
    },
    router.Handlers{
        Auth:         authHandler,
        Organizations: orgsHandler,
        Waitlist:     waitlistHandler,
    },
)
```

## Testing

### Unit Tests

Test individual functions and methods:

```go
func TestCreateOrganization(t *testing.T) {
    // Test creating organization with valid slug
    // Test creating organization with reserved slug
    // Test creating organization with invalid plan
    // Test free plan cannot have subdomain
    // Test team plan requires subdomain
}
```

### Integration Tests

Test with real database (RLS enabled):

```go
func TestRLSPolicies(t *testing.T) {
    // Test user can only see their organizations
    // Test user cannot see other user's orgs
    // Test member can view org members
    // Test only admin can invite members
    // Test only owner can delete org
}
```

### E2E Tests

Test full authentication flows:

```go
func TestFullAuthFlow(t *testing.T) {
    // Sign up new user
    // Create organization
    // Invite team member
    // Accept invitation
    // Verify access via subdomain
    // Test RLS enforcement
}
```

## Security Considerations

### 1. JWT Validation

- ✅ **Verify signature** using Supabase public key
- ✅ **Check expiration** (`exp` claim)
- ✅ **Validate issuer** (`iss` claim)
- ✅ **Extract user ID** from `sub` claim
- ✅ **Handle refresh tokens** properly

### 2. RLS Enforcement

- ✅ **Always enabled** in production
- ✅ **Service role** only for internal operations
- ✅ **Test policies** thoroughly
- ✅ **Audit queries** that bypass RLS
- ✅ **Set `auth.uid()`** for all user queries

### 3. Subdomain Security

- ✅ **Validate format** strictly
- ✅ **Prevent subdomain takeover** via reserved list
- ✅ **Verify org exists** before processing request
- ✅ **Check user membership** in org
- ✅ **Rate limit** subdomain lookups

### 4. Invitation Security

- ✅ **Use cryptographically secure tokens** (UUID v4)
- ✅ **Set expiration** (7 days recommended)
- ✅ **Verify email match** on acceptance
- ✅ **Single use tokens** (status changes to accepted)
- ✅ **Allow revocation** by admins

### 5. Input Validation

- ✅ **Sanitize all inputs** before database queries
- ✅ **Validate UUIDs** format
- ✅ **Check email format** before invitations
- ✅ **Limit string lengths** (org name, slug, etc.)
- ✅ **Prevent SQL injection** (use parameterized queries)

### 6. Error Handling

- ✅ **Don't leak sensitive info** in error messages
- ✅ **Log security events** (failed logins, unauthorized access)
- ✅ **Rate limit** authentication attempts
- ✅ **Return generic errors** to clients
- ✅ **Monitor Sentry** for security issues

## Helper Functions

The system includes several PostgreSQL functions for common operations:

### User Functions

- `get_user_organizations(user_id)` - Get all orgs for a user
- `is_organization_member(user_id, org_id)` - Check membership
- `has_organization_role(user_id, org_id, role)` - Check role
- `is_organization_admin(user_id, org_id)` - Check admin/owner

### Organization Functions

- `get_organization_by_subdomain(slug)` - Find org by subdomain
- `get_organization_members_detailed(org_id)` - Members with user info
- `soft_delete_organization(org_id)` - Soft delete org

### Invitation Functions

- `accept_invitation(token, user_id)` - Accept invite and add to org
- `expire_old_invitations()` - Mark expired invites
- `get_pending_invitations(org_id)` - Get pending invites with details

### Validation Functions

- `is_subdomain_reserved(subdomain)` - Check if reserved
- `is_subdomain_available(subdomain)` - Check if available

## API Endpoints (To Implement)

### Auth Endpoints

```
POST   /api/auth/signup           # Sign up new user
POST   /api/auth/login            # Login
POST   /api/auth/logout           # Logout
POST   /api/auth/refresh          # Refresh token
GET    /api/auth/me               # Get current user
PUT    /api/auth/me               # Update profile
```

### Organization Endpoints

```
GET    /api/organizations         # List user's organizations
POST   /api/organizations         # Create organization
GET    /api/organizations/:id     # Get organization details
PUT    /api/organizations/:id     # Update organization
DELETE /api/organizations/:id     # Soft delete organization

GET    /api/organizations/:id/members      # List members
POST   /api/organizations/:id/members      # Add member (via invitation)
PUT    /api/organizations/:id/members/:id  # Update member role
DELETE /api/organizations/:id/members/:id  # Remove member
```

### Invitation Endpoints

```
GET    /api/organizations/:id/invitations        # List invitations
POST   /api/organizations/:id/invitations        # Create invitation
DELETE /api/organizations/:id/invitations/:id    # Revoke invitation

GET    /api/invitations/me                       # My pending invitations
POST   /api/invitations/:token/accept            # Accept invitation
```

## Environment Variables

Add to `apps/api/.env`:

```env
# Supabase
SUPABASE_URL=https://your-project.supabase.co
SUPABASE_ANON_KEY=your-anon-key
SUPABASE_SERVICE_ROLE_KEY=your-service-role-key

# Database (Supabase PostgreSQL)
DATABASE_URL=postgresql://postgres:password@db.project.supabase.co:5432/postgres

# JWT
JWT_SECRET=your-jwt-secret

# App
APP_URL=https://ryva.dev
ALLOWED_ORIGINS=https://ryva.dev,https://*.ryva.dev
```

## Next Steps

1. ✅ Migrations created
2. ✅ SQL queries written
3. ✅ SQLc configured
4. ⏳ Run migrations: `make db-migrate-up`
5. ⏳ Generate code: `make sqlc-generate`
6. ⏳ Implement Go modules (auth, organizations)
7. ⏳ Implement middleware (auth, tenant)
8. ⏳ Write comprehensive tests
9. ⏳ Update main.go with new modules
10. ⏳ Test RLS policies thoroughly
11. ⏳ Implement frontend auth flow
12. ⏳ Add subdomain routing in Caddy

## Resources

- [Supabase Auth Documentation](https://supabase.com/docs/guides/auth)
- [PostgreSQL RLS Documentation](https://www.postgresql.org/docs/current/ddl-rowsecurity.html)
- [SQLc Documentation](https://docs.sqlc.dev/)
- [Go Chi Router](https://github.com/go-chi/chi)

---

**Last Updated**: December 6, 2024
**Status**: 🚧 Database schema complete, implementation in progress
