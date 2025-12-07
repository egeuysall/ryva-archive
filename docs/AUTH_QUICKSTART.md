# Auth System Quick Reference

Quick reference guide for Ryva's authentication and multi-tenant system.

## Quick Start

### 1. Run Migrations

```bash
# Check status
make db-migrate-status

# Run all migrations
make db-migrate-up

# Generate type-safe Go code
make sqlc-generate
```

### 2. Verify Database

```sql
-- Check tables exist
SELECT tablename FROM pg_tables WHERE schemaname = 'public';

-- Verify RLS is enabled
SELECT tablename, rowsecurity FROM pg_tables
WHERE schemaname = 'public' AND rowsecurity = true;

-- Check reserved subdomains
SELECT COUNT(*) FROM public.reserved_subdomains;
```

### 3. Test Basic Operations

```sql
-- Create a test user (simulating Supabase auth trigger)
INSERT INTO auth.users (id, email) VALUES
  ('123e4567-e89b-12d3-a456-426614174000', 'test@example.com');
-- public.users record created automatically via trigger

-- Create an organization
INSERT INTO public.organizations (name, slug, plan, created_by) VALUES
  ('ACME Corp', 'acme', 'team', '123e4567-e89b-12d3-a456-426614174000');
-- Creator automatically added as owner via trigger

-- Check membership
SELECT * FROM public.organization_members
WHERE user_id = '123e4567-e89b-12d3-a456-426614174000';

-- Verify subdomain availability
SELECT public.is_subdomain_available('apple');
SELECT public.is_subdomain_reserved('api');
```

## Common Operations

### User Operations

```go
// Get user by ID
user, err := queries.GetUserByID(ctx, userID)

// Get user by email
user, err := queries.GetUserByEmail(ctx, email)

// Update user profile
user, err := queries.UpdateUserProfile(ctx, auth.UpdateUserProfileParams{
    ID: userID,
    FullName: "John Doe",
    AvatarUrl: "https://...",
})

// Get user with organizations
userWithOrgs, err := queries.GetUserWithOrganizations(ctx, userID)
```

### Organization Operations

```go
// Create organization
org, err := queries.CreateOrganization(ctx, organizations.CreateOrganizationParams{
    Name: "ACME Corp",
    Slug: pgtype.Text{String: "acme", Valid: true},
    Plan: organizations.OrganizationPlanTeam,
    Settings: []byte(`{}`),
    CreatedBy: userID,
})

// Get by slug (subdomain)
org, err := queries.GetOrganizationBySlug(ctx, "acme")

// List user's organizations
orgs, err := queries.ListUserOrganizations(ctx, userID)

// Check subdomain availability
available, err := queries.IsSubdomainAvailable(ctx, "apple")

// Update organization
org, err := queries.UpdateOrganizationName(ctx, organizations.UpdateOrganizationNameParams{
    ID: orgID,
    Name: "ACME Corporation",
})
```

### Member Operations

```go
// Add member (via invitation acceptance)
member, err := queries.CreateOrganizationMember(ctx, organizations.CreateOrganizationMemberParams{
    OrganizationID: orgID,
    UserID: newUserID,
    Role: organizations.OrganizationRoleMember,
    InvitedBy: pgtype.UUID{Bytes: inviterID, Valid: true},
})

// List organization members with details
members, err := queries.GetOrganizationMembersDetailed(ctx, orgID)

// Update member role
member, err := queries.UpdateOrganizationMemberRole(ctx, organizations.UpdateOrganizationMemberRoleParams{
    ID: memberID,
    Role: organizations.OrganizationRoleAdmin,
})

// Remove member
err := queries.DeleteOrganizationMemberByUserAndOrg(ctx, organizations.DeleteOrganizationMemberByUserAndOrgParams{
    OrganizationID: orgID,
    UserID: userID,
})

// Check if user is member
isMember, err := queries.IsOrganizationMember(ctx, organizations.IsOrganizationMemberParams{
    UserID: userID,
    OrgID: orgID,
})

// Check if user is admin
isAdmin, err := queries.IsOrganizationAdmin(ctx, organizations.IsOrganizationAdminParams{
    UserID: userID,
    OrgID: orgID,
})
```

### Invitation Operations

```go
// Create invitation (expires in 7 days)
invitation, err := queries.CreateInvitation(ctx, organizations.CreateInvitationParams{
    OrganizationID: orgID,
    Email: "newmember@example.com",
    Role: organizations.OrganizationRoleMember,
    InvitedBy: inviterID,
    ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
})

// Get invitation by token
invitation, err := queries.GetInvitationByToken(ctx, token)

// Get invitation with details
invitation, err := queries.GetInvitationByTokenWithDetails(ctx, token)

// Accept invitation
invitation, err := queries.AcceptInvitation(ctx, organizations.AcceptInvitationParams{
    ID: invitationID,
    AcceptedBy: pgtype.UUID{Bytes: userID, Valid: true},
})

// Revoke invitation
invitation, err := queries.RevokeInvitation(ctx, invitationID)

// List pending invitations
invitations, err := queries.ListPendingInvitations(ctx, orgID)

// Expire old invitations
err := queries.ExpireOldInvitations(ctx)
```

## Middleware Implementation

### Auth Middleware

```go
// apps/api/internal/shared/auth/middleware.go
func AuthMiddleware(supabase *SupabaseClient) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Extract token from Authorization header
            token := extractBearerToken(r)
            if token == "" {
                http.Error(w, "Unauthorized", http.StatusUnauthorized)
                return
            }

            // Verify JWT with Supabase
            claims, err := supabase.VerifyToken(token)
            if err != nil {
                http.Error(w, "Invalid token", http.StatusUnauthorized)
                return
            }

            // Extract user ID from claims
            userID := claims.Sub

            // Add to context
            ctx := context.WithValue(r.Context(), "user_id", userID)
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}
```

### Tenant Middleware

```go
// apps/api/internal/shared/tenant/middleware.go
func TenantMiddleware(queries *organizations.Queries) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            // Extract subdomain from Host header
            subdomain := extractSubdomain(r.Host)

            // Skip if no subdomain or is main domain
            if subdomain == "" || subdomain == "www" {
                next.ServeHTTP(w, r)
                return
            }

            // Validate subdomain is not reserved
            reserved, err := queries.IsSubdomainReserved(r.Context(), subdomain)
            if err != nil || reserved {
                http.Error(w, "Invalid subdomain", http.StatusBadRequest)
                return
            }

            // Look up organization
            org, err := queries.GetOrganizationBySlug(r.Context(), subdomain)
            if err != nil {
                http.Error(w, "Organization not found", http.StatusNotFound)
                return
            }

            // Add to context
            ctx := context.WithValue(r.Context(), "organization_id", org.ID)
            ctx = context.WithValue(ctx, "organization", org)
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}

func extractSubdomain(host string) string {
    parts := strings.Split(host, ".")
    if len(parts) >= 3 {
        return parts[0]
    }
    return ""
}
```

## Testing RLS Policies

### Test as User

```sql
-- Set session to act as specific user
SET LOCAL ROLE authenticated;
SET LOCAL request.jwt.claims = '{"sub": "123e4567-e89b-12d3-a456-426614174000"}';

-- Try to query organizations (should only see user's orgs)
SELECT * FROM public.organizations;

-- Try to query other user's data (should return nothing)
SELECT * FROM public.users WHERE id != '123e4567-e89b-12d3-a456-426614174000';

-- Reset
RESET ROLE;
```

### Test Policies

```go
func TestRLSPolicies(t *testing.T) {
    // Setup test database with RLS enabled
    db := setupTestDB(t)
    queries := organizations.New(db)

    // Create two users
    user1 := createTestUser(t, db)
    user2 := createTestUser(t, db)

    // User 1 creates organization
    org := createTestOrg(t, queries, user1.ID)

    // Set context as user2 (should not see user1's org)
    ctx := setUserContext(context.Background(), user2.ID)

    _, err := queries.GetOrganizationByID(ctx, org.ID)
    assert.Error(t, err) // Should fail due to RLS

    // Set context as user1 (should see own org)
    ctx = setUserContext(context.Background(), user1.ID)

    foundOrg, err := queries.GetOrganizationByID(ctx, org.ID)
    assert.NoError(t, err)
    assert.Equal(t, org.ID, foundOrg.ID)
}
```

## Helper Functions Reference

```sql
-- User functions
SELECT * FROM public.get_user_organizations('user-uuid');
SELECT public.is_organization_member('user-uuid', 'org-uuid');
SELECT public.has_organization_role('user-uuid', 'org-uuid', 'admin');
SELECT public.is_organization_admin('user-uuid', 'org-uuid');

-- Organization functions
SELECT * FROM public.get_organization_by_subdomain('acme');
SELECT * FROM public.get_organization_members_detailed('org-uuid');
SELECT public.soft_delete_organization('org-uuid');

-- Invitation functions
SELECT * FROM public.accept_invitation('token-uuid', 'user-uuid');
SELECT public.expire_old_invitations();
SELECT * FROM public.get_pending_invitations('org-uuid');

-- Validation functions
SELECT public.is_subdomain_reserved('api');
SELECT public.is_subdomain_available('apple');
```

## Common Patterns

### Create Organization Flow

```go
func (s *Service) CreateOrganization(ctx context.Context, req CreateOrgRequest) (*Organization, error) {
    // Get current user from context
    userID := GetUserIDFromContext(ctx)

    // Validate plan + subdomain combination
    if req.Plan == "free" && req.Slug != "" {
        return nil, errors.New("free plan cannot have subdomain")
    }
    if req.Plan != "free" && req.Slug == "" {
        return nil, errors.New("paid plans require subdomain")
    }

    // Check subdomain availability (if provided)
    if req.Slug != "" {
        available, err := s.repo.IsSubdomainAvailable(ctx, req.Slug)
        if err != nil {
            return nil, err
        }
        if !available {
            return nil, errors.New("subdomain not available")
        }
    }

    // Create organization (triggers will add creator as owner)
    org, err := s.repo.CreateOrganization(ctx, CreateOrgParams{
        Name: req.Name,
        Slug: req.Slug,
        Plan: req.Plan,
        CreatedBy: userID,
    })
    if err != nil {
        return nil, err
    }

    return org, nil
}
```

### Invite Member Flow

```go
func (s *Service) InviteMember(ctx context.Context, req InviteMemberRequest) (*Invitation, error) {
    // Get current user
    userID := GetUserIDFromContext(ctx)

    // Verify user is admin of organization
    isAdmin, err := s.repo.IsOrganizationAdmin(ctx, userID, req.OrganizationID)
    if err != nil {
        return nil, err
    }
    if !isAdmin {
        return nil, errors.New("not authorized")
    }

    // Check if user already a member
    exists, err := s.repo.MemberExists(ctx, req.OrganizationID, req.Email)
    if err != nil {
        return nil, err
    }
    if exists {
        return nil, errors.New("user already a member")
    }

    // Check for pending invitation
    pending, err := s.repo.PendingInvitationExists(ctx, req.OrganizationID, req.Email)
    if err != nil {
        return nil, err
    }
    if pending {
        return nil, errors.New("invitation already sent")
    }

    // Create invitation (expires in 7 days)
    invitation, err := s.repo.CreateInvitation(ctx, CreateInvitationParams{
        OrganizationID: req.OrganizationID,
        Email: req.Email,
        Role: req.Role,
        InvitedBy: userID,
        ExpiresAt: time.Now().Add(7 * 24 * time.Hour),
    })
    if err != nil {
        return nil, err
    }

    // Send invitation email
    go s.emailClient.SendInvitation(invitation)

    return invitation, nil
}
```

### Accept Invitation Flow

```go
func (s *Service) AcceptInvitation(ctx context.Context, token string) error {
    // Get current user
    userID := GetUserIDFromContext(ctx)

    // Get invitation with details
    invitation, err := s.repo.GetInvitationByTokenWithDetails(ctx, token)
    if err != nil {
        return err
    }

    // Verify invitation is for current user's email
    user, err := s.repo.GetUserByID(ctx, userID)
    if err != nil {
        return err
    }
    if user.Email != invitation.Email {
        return errors.New("invitation not for this user")
    }

    // Verify not expired
    if time.Now().After(invitation.ExpiresAt) {
        return errors.New("invitation expired")
    }

    // Accept invitation (adds user to org via trigger/function)
    err = s.repo.AcceptInvitation(ctx, invitation.ID, userID)
    if err != nil {
        return err
    }

    return nil
}
```

## Troubleshooting

### Migration Issues

```bash
# Check migration status
make db-migrate-status

# Force to specific version
make db-migrate-force version=5

# Rollback and rerun
make db-migrate-down
make db-migrate-up
```

### RLS Not Working

```sql
-- Verify RLS is enabled
SELECT tablename, rowsecurity FROM pg_tables WHERE schemaname = 'public';

-- Check policies exist
SELECT schemaname, tablename, policyname FROM pg_policies WHERE schemaname = 'public';

-- Test with service role (bypasses RLS)
SET ROLE service_role;
SELECT * FROM public.organizations; -- Should see all

-- Test with authenticated user (enforces RLS)
SET ROLE authenticated;
SET LOCAL request.jwt.claims = '{"sub": "user-uuid"}';
SELECT * FROM public.organizations; -- Should see only user's orgs
```

### SQLc Generation Fails

```bash
# Verify sqlc.yml is valid
make sqlc-verify

# Check SQL syntax
psql -f apps/api/db/queries/auth/users.sql

# Regenerate
make sqlc-generate
```

## Next Steps

1. ✅ Run migrations
2. ✅ Generate SQLc code
3. ⏳ Implement auth module
4. ⏳ Implement organizations module
5. ⏳ Add middleware
6. ⏳ Write tests
7. ⏳ Test RLS policies
8. ⏳ Integrate with frontend

---

**See Also:**

- [Full Architecture Docs](./AUTH_ARCHITECTURE.md)
- [Testing Guide](./TESTING.md)
- [API Documentation](./README.md)
