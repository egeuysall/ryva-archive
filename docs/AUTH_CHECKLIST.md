# Auth System Implementation Checklist

Complete checklist for implementing Ryva's multi-tenant authentication system.

## Phase 1: Database Setup ✅ COMPLETE

- [x] Create users table migration
- [x] Create organizations table migration
- [x] Create organization_members table migration
- [x] Create invitations table migration
- [x] Create helper functions migration
- [x] Create RLS policies migration
- [x] Add reserved subdomains list
- [x] Create SQL query files for auth domain
- [x] Create SQL query files for organizations domain
- [x] Update sqlc.yml configuration
- [x] Update Makefile with migration commands
- [x] Write comprehensive documentation

## Phase 2: Database Migration & Validation ⏳ PENDING

- [ ] Backup database before running migrations
- [ ] Review all migration files thoroughly
- [ ] Run `make db-migrate-status` to check current state
- [ ] Run `make db-migrate-up` to apply migrations
- [ ] Verify tables created: `\dt public.*` in psql
- [ ] Verify RLS enabled on all tables
- [ ] Check reserved_subdomains populated (86 entries)
- [ ] Test helper functions manually
- [ ] Verify triggers working (user creation, org owner)
- [ ] Test RLS policies with different user contexts

## Phase 3: Code Generation ⏳ PENDING

- [ ] Run `make sqlc-verify` to validate SQL
- [ ] Run `make sqlc-generate` to generate Go code
- [ ] Verify generated files in `internal/db/auth/`
- [ ] Verify generated files in `internal/db/organizations/`
- [ ] Check for any SQLc errors or warnings
- [ ] Review generated Go structs and interfaces

## Phase 4: Go Module Structure 🔄 TODO

### Auth Module

- [ ] Create `apps/api/internal/modules/auth/` directory
- [ ] Implement `models.go` - Domain models
  - [ ] User model
  - [ ] Session model
  - [ ] Token models
- [ ] Implement `dto.go` - Request/Response DTOs
  - [ ] SignUpRequest/Response
  - [ ] LoginRequest/Response
  - [ ] UpdateProfileRequest/Response
  - [ ] MeResponse
- [ ] Implement `repository.go` - Database operations
  - [ ] NewRepository constructor
  - [ ] GetUserByID
  - [ ] GetUserByEmail
  - [ ] CreateUser
  - [ ] UpdateUser
  - [ ] GetUserWithOrganizations
- [ ] Implement `service.go` - Business logic
  - [ ] NewService constructor
  - [ ] SignUp (integrate with Supabase)
  - [ ] Login (verify with Supabase)
  - [ ] Logout
  - [ ] RefreshToken
  - [ ] GetMe (current user + orgs)
  - [ ] UpdateProfile
- [ ] Implement `handler.go` - HTTP handlers
  - [ ] NewHandler constructor
  - [ ] POST /auth/signup
  - [ ] POST /auth/login
  - [ ] POST /auth/logout
  - [ ] POST /auth/refresh
  - [ ] GET /auth/me
  - [ ] PUT /auth/me
- [ ] Implement `middleware.go` - Auth middleware
  - [ ] AuthMiddleware (verify JWT)
  - [ ] RequireAuth (require authenticated user)
  - [ ] OptionalAuth (auth optional)

### Organizations Module

- [ ] Create `apps/api/internal/modules/organizations/` directory
- [ ] Implement `models.go` - Domain models
  - [ ] Organization model
  - [ ] Member model
  - [ ] Invitation model
- [ ] Implement `dto.go` - Request/Response DTOs
  - [ ] CreateOrganizationRequest/Response
  - [ ] UpdateOrganizationRequest/Response
  - [ ] InviteMemberRequest/Response
  - [ ] AcceptInvitationRequest/Response
  - [ ] UpdateMemberRoleRequest/Response
- [ ] Implement `repository.go` - Database operations
  - [ ] NewRepository constructor
  - [ ] Organization CRUD methods
  - [ ] Member CRUD methods
  - [ ] Invitation CRUD methods
  - [ ] Subdomain validation methods
- [ ] Implement `service.go` - Business logic
  - [ ] NewService constructor
  - [ ] CreateOrganization (validate subdomain)
  - [ ] GetOrganization
  - [ ] UpdateOrganization
  - [ ] DeleteOrganization (soft delete)
  - [ ] ListUserOrganizations
  - [ ] InviteMember (send email)
  - [ ] AcceptInvitation
  - [ ] RevokeInvitation
  - [ ] UpdateMemberRole
  - [ ] RemoveMember
  - [ ] ListMembers
- [ ] Implement `handler.go` - HTTP handlers
  - [ ] NewHandler constructor
  - [ ] GET /organizations
  - [ ] POST /organizations
  - [ ] GET /organizations/:id
  - [ ] PUT /organizations/:id
  - [ ] DELETE /organizations/:id
  - [ ] GET /organizations/:id/members
  - [ ] PUT /organizations/:id/members/:id
  - [ ] DELETE /organizations/:id/members/:id
  - [ ] GET /organizations/:id/invitations
  - [ ] POST /organizations/:id/invitations
  - [ ] DELETE /organizations/:id/invitations/:id
  - [ ] GET /invitations/me
  - [ ] POST /invitations/:token/accept

## Phase 5: Shared Utilities 🔄 TODO

### Supabase Integration

- [ ] Create `apps/api/internal/shared/auth/supabase.go`
  - [ ] SupabaseClient struct
  - [ ] NewSupabaseClient constructor
  - [ ] VerifyToken method
  - [ ] GetUser method
  - [ ] RefreshToken method
- [ ] Create `apps/api/internal/shared/auth/jwt.go`
  - [ ] ParseJWT function
  - [ ] ValidateJWT function
  - [ ] ExtractClaims function
- [ ] Create `apps/api/internal/shared/auth/context.go`
  - [ ] GetUserIDFromContext
  - [ ] SetUserIDInContext
  - [ ] GetOrganizationIDFromContext
  - [ ] SetOrganizationIDInContext

### Tenant/Subdomain Handling

- [ ] Create `apps/api/internal/shared/tenant/extractor.go`
  - [ ] ExtractSubdomain function
  - [ ] ValidateSubdomainFormat function
- [ ] Create `apps/api/internal/shared/tenant/validator.go`
  - [ ] IsReservedSubdomain function
  - [ ] IsSubdomainAvailable function
- [ ] Create `apps/api/internal/shared/tenant/middleware.go`
  - [ ] TenantMiddleware function
  - [ ] RequireTenant middleware
  - [ ] OptionalTenant middleware

## Phase 6: Integration 🔄 TODO

- [ ] Update `apps/api/cmd/server/main.go`
  - [ ] Initialize Supabase client
  - [ ] Initialize auth module
  - [ ] Initialize organizations module
  - [ ] Add auth middleware to router
  - [ ] Add tenant middleware to router
  - [ ] Register auth routes
  - [ ] Register organization routes
- [ ] Update `apps/api/internal/router/router.go`
  - [ ] Add auth handler to Handlers struct
  - [ ] Add organizations handler to Handlers struct
  - [ ] Register auth routes
  - [ ] Register organization routes
  - [ ] Apply auth middleware
  - [ ] Apply tenant middleware

## Phase 7: Testing - Unit Tests 🔄 TODO

### Auth Module Tests

- [ ] `apps/api/internal/modules/auth/repository_test.go`
  - [ ] Test GetUserByID
  - [ ] Test GetUserByEmail
  - [ ] Test CreateUser
  - [ ] Test UpdateUser
- [ ] `apps/api/internal/modules/auth/service_test.go`
  - [ ] Test SignUp with mock Supabase
  - [ ] Test Login with mock Supabase
  - [ ] Test GetMe
  - [ ] Test UpdateProfile
- [ ] `apps/api/internal/modules/auth/handler_test.go`
  - [ ] Test signup endpoint
  - [ ] Test login endpoint
  - [ ] Test me endpoint
  - [ ] Test update profile endpoint

### Organizations Module Tests

- [ ] `apps/api/internal/modules/organizations/repository_test.go`
  - [ ] Test organization CRUD
  - [ ] Test member CRUD
  - [ ] Test invitation CRUD
  - [ ] Test subdomain validation
- [ ] `apps/api/internal/modules/organizations/service_test.go`
  - [ ] Test CreateOrganization with subdomain validation
  - [ ] Test InviteMember
  - [ ] Test AcceptInvitation
  - [ ] Test UpdateMemberRole
  - [ ] Test RemoveMember (cannot remove last owner)
- [ ] `apps/api/internal/modules/organizations/handler_test.go`
  - [ ] Test organization endpoints
  - [ ] Test member endpoints
  - [ ] Test invitation endpoints

## Phase 8: Testing - Integration Tests 🔄 TODO

- [ ] `apps/api/tests/integration/auth/auth_flow_test.go`
  - [ ] Test complete signup flow
  - [ ] Test login flow
  - [ ] Test profile update
  - [ ] Test token refresh
- [ ] `apps/api/tests/integration/organizations/org_flow_test.go`
  - [ ] Test create organization with subdomain
  - [ ] Test invite member flow
  - [ ] Test accept invitation flow
  - [ ] Test member role update
  - [ ] Test member removal
- [ ] `apps/api/tests/integration/rls/policies_test.go`
  - [ ] Test user can only see own organizations
  - [ ] Test user can see org members
  - [ ] Test non-member cannot see organization
  - [ ] Test only admin can invite members
  - [ ] Test only owner can delete organization
  - [ ] Test cannot remove last owner

## Phase 9: Testing - E2E Tests 🔄 TODO

- [ ] `apps/api/tests/e2e/auth_e2e_test.go`
  - [ ] Full signup → login → create org → invite member flow
  - [ ] Test subdomain access
  - [ ] Test RLS enforcement end-to-end
  - [ ] Test permission boundaries

## Phase 10: Environment Configuration 🔄 TODO

- [ ] Add to `apps/api/.env.example`
  - [ ] SUPABASE_URL
  - [ ] SUPABASE_ANON_KEY
  - [ ] SUPABASE_SERVICE_ROLE_KEY
  - [ ] JWT_SECRET
  - [ ] APP_URL
  - [ ] ALLOWED_ORIGINS (with wildcards)
- [ ] Update documentation with env var setup
- [ ] Add validation for required env vars on startup

## Phase 11: Documentation Updates 🔄 TODO

- [ ] Update `README.md` with auth system overview
- [ ] Create API documentation for endpoints
- [ ] Add examples to `AUTH_QUICKSTART.md`
- [ ] Document error codes and responses
- [ ] Create Postman/Thunder collection for API testing
- [ ] Add troubleshooting guide

## Phase 12: Frontend Integration 🔄 TODO

- [ ] Implement Supabase client in frontend
- [ ] Create auth store (Zustand)
- [ ] Create auth hooks (TanStack Query)
- [ ] Implement signup flow
- [ ] Implement login flow
- [ ] Implement logout flow
- [ ] Implement profile update
- [ ] Create organization management UI
- [ ] Create team invitation UI
- [ ] Implement subdomain routing
- [ ] Add auth guards to protected routes

## Phase 13: Infrastructure 🔄 TODO

- [ ] Update Caddy config for subdomain routing
- [ ] Add wildcard SSL certificate for \*.ryva.dev
- [ ] Configure CORS for subdomains
- [ ] Set up monitoring for auth endpoints
- [ ] Configure rate limiting for auth endpoints
- [ ] Set up alerts for failed login attempts
- [ ] Configure session management

## Phase 14: Security Audit 🔄 TODO

- [ ] Review all RLS policies
- [ ] Test permission boundaries thoroughly
- [ ] Audit JWT token handling
- [ ] Review subdomain validation
- [ ] Test invitation security (expiration, single-use)
- [ ] Verify no sensitive data in error messages
- [ ] Test rate limiting effectiveness
- [ ] Review CORS configuration
- [ ] Audit logging (what's logged, what's not)
- [ ] Security scan with gosec
- [ ] Dependency audit with govulncheck

## Phase 15: Performance Testing 🔄 TODO

- [ ] Load test auth endpoints
- [ ] Load test organization queries with RLS
- [ ] Optimize slow queries
- [ ] Add database indexes where needed
- [ ] Test concurrent invitation acceptance
- [ ] Profile memory usage
- [ ] Test subdomain lookup performance
- [ ] Optimize JSON aggregation queries

## Phase 16: Production Readiness 🔄 TODO

- [ ] All tests passing with 80%+ coverage
- [ ] Documentation complete and reviewed
- [ ] Security audit complete
- [ ] Performance testing complete
- [ ] Environment variables documented
- [ ] Migration rollback plan documented
- [ ] Monitoring and alerts configured
- [ ] Error tracking (Sentry) configured
- [ ] Backup strategy verified
- [ ] Disaster recovery plan documented

## Notes

### Current Status

- ✅ Phase 1 complete: All migrations and queries created
- ⏳ Phase 2 next: Run migrations and validate database
- 🔄 Phases 3-16: Implementation pending

### Key Decisions Made

1. Using Supabase Auth for authentication
2. Extending auth.users with public.users for profiles
3. Subdomain-based multi-tenancy for paid plans
4. PostgreSQL RLS for data isolation
5. SQLc for type-safe queries
6. Role hierarchy: owner > admin > member
7. Soft deletes for organizations
8. 7-day expiration for invitations

### Testing Strategy

- Unit tests: 80% coverage target
- Integration tests: Test RLS policies thoroughly
- E2E tests: Full user flows including subdomain access
- Security tests: Permission boundaries and edge cases
- Performance tests: Load testing with realistic data

### Deployment Strategy

1. Review and test in development
2. Deploy to staging with test data
3. Run full test suite
4. Monitor for issues
5. Deploy to production with migration plan
6. Monitor closely for first 24 hours

---

**Last Updated**: December 6, 2024
**Status**: Phase 1 complete, ready for Phase 2
**Next Action**: Review migrations, then run `make db-migrate-up`
