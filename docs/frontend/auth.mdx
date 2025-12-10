# Frontend Authentication Implementation

Full authentication and onboarding system for Ryva web app using Supabase, Go API, TanStack Query, and Zustand store.

## Architecture

**Layer Responsibilities:**

- **Supabase:** Authentication (email/password, OAuth), JWT issuing, session management
- **Go API:** User profiles, preferences, organizations, onboarding
- **TanStack Query:** Server state caching, invalidation, optimistic updates
- **Zustand:** Client-side auth state (session user)

## Implementation

**Core Infrastructure:**

- Supabase browser/server clients with session middleware
- API client with automatic JWT injection
- Zustand store and TanStack Query hooks
- Route protection middleware for `/app/*`

**Authentication:**

- Email/password login and signup
- OAuth (Google and GitHub)
- Email confirmation flow
- `/login` and `/signup` pages

**Auth Pages:**

- `/login` - Email/password and OAuth (Google, GitHub)
- `/signup` - Registration and OAuth
- `/forgot-password` - Password reset request
- `/reset-password` - Password reset form (from email link)
- `/auth/callback` - OAuth redirect handler (route handler, not a page)

**Onboarding:**

- `/onboarding` - 2-step flow (Welcome + Profile setup)
- Auto-redirect from app if incomplete
- API integration for completion

**app:**

- `/app` - Protected home page
- `/app/settings` - Profile and organization management
- Layout with navigation
- Onboarding status check
- User profile display

**API Hooks** (`use-auth-api.ts`):

| Hook                      | Method | Endpoint                           |
| ------------------------- | ------ | ---------------------------------- |
| `useUser()`               | GET    | `/api/v1/auth/me`                  |
| `useUpdateProfile()`      | PATCH  | `/api/v1/auth/profile`             |
| `useCompleteOnboarding()` | POST   | `/api/v1/auth/onboarding/complete` |
| `usePreferences()`        | GET    | `/api/v1/auth/preferences`         |
| `useUpdatePreferences()`  | PUT    | `/api/v1/auth/preferences`         |

## Testing

Start both servers and test all flows:

```bash
# Terminal 1: Go API
cd apps/api && go run cmd/server/main.go

# Terminal 2: Next.js
cd apps/web && pnpm dev
```

Test signup, OAuth, onboarding, app access, profile updates, and sign out flows.

## User Flows

- New User: Sign up → Email confirmation → Login → /onboarding → /app
- Existing User (complete): Login → /app
- Existing User (incomplete): Login → /onboarding → /app
- OAuth User (first time): OAuth → /onboarding → /app
- OAuth User (returning): OAuth → /app
- Forgot Password: /forgot-password → Email sent → Click link → /reset-password → Update password → /login

## Password Reset Flow

1. User clicks "Forgot your password?" on login page
2. Redirected to `/forgot-password`
3. User enters email address
4. Supabase sends password reset email with magic link
5. User clicks link in email → redirected to `/reset-password`
6. User enters new password (must be 6+ characters)
7. Password updated via `supabase.auth.updateUser()`
8. Success message shown → auto-redirect to `/login`

## Legal Pages

- `/terms` - Terms of Service (marketing layout)
- `/privacy` - Privacy Policy (marketing layout)
- Both linked from auth forms and accessible publicly

## Security

- JWT in httpOnly cookie (XSS protection)
- CSRF protection (Supabase SSR)
- Server-side session validation
- Protected routes middleware
- HTTPS required in production
- Go API validates JWT via JWKS
- Password reset tokens expire (Supabase default: 1 hour)
- Password minimum length: 6 characters
