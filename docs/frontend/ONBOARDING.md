# Onboarding Flow Implementation

## Overview

Simple 2-step onboarding flow for new Ryva users. App layout checks if onboarding is complete and redirects accordingly.

---

## Components

### OnboardingFlow (`onboarding-flow.tsx`)

**Props:**

- `initialName?: string | null` - User's name from Supabase metadata
- `userEmail?: string` - User's email

**Steps:**

1. **Welcome Step**
   - Shows Ryva value props
   - 3 numbered benefits
   - Continue button

2. **Profile Step**
   - Email (disabled, display only)
   - Full name (editable)
   - Back button
   - Complete setup button

**API Calls:**

- Updates profile if name changed
- Marks onboarding complete
- Redirects to `/app`

---

## App

### Layout (`app/layout.tsx`)

**Features:**

- Server Component
- Checks authentication (redirects to `/login` if not authenticated)
- Calls Go API to check `onboarding_completed`
- Redirects to `/onboarding` if incomplete
- Shows header with navigation
- Displays user email

**Navigation:**

- App
- Settings

### Home Page (`app/page.tsx`)

Simple placeholder showing:

- Welcome message
- Stats cards (projects, tasks, focus time)
- Getting started checklist

### Settings Page (`app/settings/page.tsx`)

**Features:**

- Profile section (email, name, avatar URL)
- Organizations list
- Sign out button

**Uses:**

- `useUser()` - Fetch current user
- `useUpdateProfile()` - Update profile
- Supabase `signOut()` - Logout

---

## Styling

Follows `home-client.tsx` pattern:

- Clean, centered layouts
- Light rays + grid pattern backgrounds
- Minimal, focused UI
- Animations with motion/react
