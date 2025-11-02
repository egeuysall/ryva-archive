# State Management Guide

This document covers state management in the Ryva application using TanStack Query and Zustand.

## Table of Contents

- [Overview](#overview)
- [TanStack Query (React Query)](#tanstack-query-react-query)
  - [Setup](#setup)
  - [Queries](#queries)
  - [Mutations](#mutations)
  - [Best Practices](#best-practices)
- [Zustand](#zustand)
  - [Setup](#zustand-setup)
  - [Creating Stores](#creating-stores)
  - [Using Stores](#using-stores)
  - [Best Practices](#zustand-best-practices)
- [When to Use What](#when-to-use-what)
- [Examples](#examples)

## Overview

Ryva uses two state management solutions:

1. **TanStack Query (React Query)** - For server state (API data, caching, synchronization)
2. **Zustand** - For client state (UI state, user preferences, local-only data)

### Why Two Solutions?

- **Server State** (TanStack Query): Asynchronous, cached, can become stale, owned by server
- **Client State** (Zustand): Synchronous, always fresh, owned by client

This separation keeps concerns clear and leverages the strengths of each library.

## TanStack Query (React Query)

TanStack Query manages server state with automatic caching, background updates, and request deduplication.

### Setup

The QueryClient is configured in `src/lib/query-client.ts` and provided to the app via `Providers` in the root layout.

```tsx
// Already configured in src/lib/providers.tsx
import { Providers } from '@/lib/providers';

// In app/layout.tsx
export default function RootLayout({ children }) {
  return (
    <html>
      <body>
        <Providers>{children}</Providers>
      </body>
    </html>
  );
}
```

### Queries

Queries are for fetching data. They automatically handle loading, error states, and caching.

#### Basic Query

```tsx
import { useQuery } from '@tanstack/react-query';
import { queryKeys } from '@/lib/query-client';

function UserProfile({ userId }: { userId: string }) {
  const { data, isLoading, error } = useQuery({
    queryKey: queryKeys.users.detail(userId),
    queryFn: async () => {
      const res = await fetch(`/api/users/${userId}`);
      if (!res.ok) throw new Error('Failed to fetch user');
      return res.json();
    },
  });

  if (isLoading) return <div>Loading...</div>;
  if (error) return <div>Error: {error.message}</div>;

  return <div>{data.name}</div>;
}
```

#### Query with Options

```tsx
const { data } = useQuery({
  queryKey: queryKeys.users.detail(userId),
  queryFn: fetchUser,
  staleTime: 5 * 60 * 1000, // 5 minutes
  enabled: !!userId, // Only run if userId exists
  refetchOnWindowFocus: false,
});
```

#### Prefetching for Better UX

```tsx
import { useQueryClient } from '@tanstack/react-query';

function UserCard({ userId }: { userId: string }) {
  const queryClient = useQueryClient();

  const prefetchUser = () => {
    queryClient.prefetchQuery({
      queryKey: queryKeys.users.detail(userId),
      queryFn: () => fetchUser(userId),
    });
  };

  return (
    <Link to={`/users/${userId}`} onMouseEnter={prefetchUser}>
      View User
    </Link>
  );
}
```

### Mutations

Mutations are for creating, updating, or deleting data.

#### Basic Mutation

```tsx
import { useMutation, useQueryClient } from '@tanstack/react-query';

function CreateUserForm() {
  const queryClient = useQueryClient();

  const createUser = useMutation({
    mutationFn: async (data: { name: string; email: string }) => {
      const res = await fetch('/api/users', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data),
      });
      if (!res.ok) throw new Error('Failed to create user');
      return res.json();
    },
    onSuccess: () => {
      // Invalidate and refetch users list
      queryClient.invalidateQueries({ queryKey: queryKeys.users.lists() });
    },
  });

  const handleSubmit = (formData: { name: string; email: string }) => {
    createUser.mutate(formData, {
      onSuccess: () => console.log('User created!'),
      onError: (error) => console.error('Error:', error),
    });
  };

  return (
    <form onSubmit={handleSubmit}>
      {createUser.isPending && <div>Creating...</div>}
      {createUser.isError && <div>Error: {createUser.error.message}</div>}
      {/* form fields */}
    </form>
  );
}
```

#### Optimistic Updates

```tsx
const updateUser = useMutation({
  mutationFn: updateUserApi,
  onMutate: async (newUser) => {
    // Cancel outgoing refetches
    await queryClient.cancelQueries({ queryKey: queryKeys.users.detail(newUser.id) });

    // Snapshot previous value
    const previousUser = queryClient.getQueryData(queryKeys.users.detail(newUser.id));

    // Optimistically update to the new value
    queryClient.setQueryData(queryKeys.users.detail(newUser.id), newUser);

    // Return context with previous value
    return { previousUser };
  },
  onError: (err, newUser, context) => {
    // Rollback on error
    queryClient.setQueryData(
      queryKeys.users.detail(newUser.id),
      context?.previousUser
    );
  },
  onSettled: (data) => {
    // Refetch after error or success
    queryClient.invalidateQueries({ queryKey: queryKeys.users.detail(data.id) });
  },
});
```

### Best Practices

1. **Use Query Keys Factory**
   ```tsx
   // ✅ Good - centralized, consistent
   queryKey: queryKeys.users.detail(userId)
   
   // ❌ Bad - magic strings, prone to typos
   queryKey: ['users', 'detail', userId]
   ```

2. **Handle All States**
   ```tsx
   // ✅ Good - handles all states
   if (isLoading) return <Spinner />;
   if (error) return <ErrorMessage error={error} />;
   if (!data) return <EmptyState />;
   return <DataDisplay data={data} />;
   
   // ❌ Bad - doesn't handle error or empty states
   return data ? <DataDisplay data={data} /> : <Spinner />;
   ```

3. **Invalidate Related Queries**
   ```tsx
   // ✅ Good - invalidates related queries
   onSuccess: () => {
     queryClient.invalidateQueries({ queryKey: queryKeys.users.lists() });
     queryClient.invalidateQueries({ queryKey: queryKeys.users.detail(userId) });
   }
   ```

4. **Don't Over-Fetch**
   ```tsx
   // ✅ Good - conditional fetching
   enabled: !!userId && isAuthenticated
   
   // ❌ Bad - fetches even when not needed
   enabled: true
   ```

## Zustand

Zustand manages client-side state with a simple, unopinionated API.

### Zustand Setup

Stores are created in `src/lib/store/` directory.

### Creating Stores

#### Basic Store

```tsx
// src/lib/store/counter-store.ts
import { create } from 'zustand';

interface CounterState {
  count: number;
  increment: () => void;
  decrement: () => void;
  reset: () => void;
}

export const useCounterStore = create<CounterState>((set) => ({
  count: 0,
  increment: () => set((state) => ({ count: state.count + 1 })),
  decrement: () => set((state) => ({ count: state.count - 1 })),
  reset: () => set({ count: 0 }),
}));
```

#### Store with Middleware

```tsx
// src/lib/store/theme-store.ts
import { create } from 'zustand';
import { persist, devtools } from 'zustand/middleware';

interface ThemeState {
  theme: 'light' | 'dark';
  setTheme: (theme: 'light' | 'dark') => void;
  toggleTheme: () => void;
}

export const useThemeStore = create<ThemeState>()(
  devtools(
    persist(
      (set) => ({
        theme: 'light',
        setTheme: (theme) => set({ theme }, false, 'setTheme'),
        toggleTheme: () =>
          set(
            (state) => ({ theme: state.theme === 'light' ? 'dark' : 'light' }),
            false,
            'toggleTheme'
          ),
      }),
      {
        name: 'theme-storage',
      }
    ),
    {
      name: 'ThemeStore',
      enabled: process.env.NODE_ENV === 'development',
    }
  )
);
```

#### Store with Selectors

```tsx
// src/lib/store/cart-store.ts
import { create } from 'zustand';

interface CartItem {
  id: string;
  name: string;
  price: number;
  quantity: number;
}

interface CartState {
  items: CartItem[];
  addItem: (item: CartItem) => void;
  removeItem: (id: string) => void;
  clearCart: () => void;
}

export const useCartStore = create<CartState>((set) => ({
  items: [],
  addItem: (item) =>
    set((state) => ({ items: [...state.items, item] })),
  removeItem: (id) =>
    set((state) => ({ items: state.items.filter((i) => i.id !== id) })),
  clearCart: () => set({ items: [] }),
}));

// Selectors for computed values
export const selectCartTotal = (state: CartState) =>
  state.items.reduce((total, item) => total + item.price * item.quantity, 0);

export const selectCartCount = (state: CartState) =>
  state.items.reduce((count, item) => count + item.quantity, 0);
```

### Using Stores

#### Basic Usage

```tsx
function Counter() {
  const count = useCounterStore((state) => state.count);
  const increment = useCounterStore((state) => state.increment);
  const decrement = useCounterStore((state) => state.decrement);

  return (
    <div>
      <p>Count: {count}</p>
      <button onClick={increment}>+</button>
      <button onClick={decrement}>-</button>
    </div>
  );
}
```

#### Optimized with Selectors

```tsx
// ✅ Good - only re-renders when count changes
function CountDisplay() {
  const count = useCounterStore((state) => state.count);
  return <div>{count}</div>;
}

// ❌ Bad - re-renders on any state change
function CountDisplay() {
  const { count } = useCounterStore();
  return <div>{count}</div>;
}
```

#### Using Custom Selectors

```tsx
function CartSummary() {
  const total = useCartStore(selectCartTotal);
  const count = useCartStore(selectCartCount);

  return (
    <div>
      <p>Items: {count}</p>
      <p>Total: ${total.toFixed(2)}</p>
    </div>
  );
}
```

#### Outside React Components

```tsx
// Get state
const count = useCounterStore.getState().count;

// Set state
useCounterStore.setState({ count: 10 });

// Subscribe to changes
const unsubscribe = useCounterStore.subscribe(
  (state) => state.count,
  (count) => console.log('Count changed:', count)
);

// Cleanup
unsubscribe();
```

### Zustand Best Practices

1. **Split Large Stores**
   ```tsx
   // ✅ Good - focused stores
   useUserStore()
   useCartStore()
   useThemeStore()
   
   // ❌ Bad - one giant store
   useAppStore() // contains everything
   ```

2. **Use Selectors for Performance**
   ```tsx
   // ✅ Good - fine-grained subscriptions
   const name = useUserStore((state) => state.user?.name);
   
   // ❌ Bad - subscribes to entire store
   const { user } = useUserStore();
   const name = user?.name;
   ```

3. **Keep Actions Simple**
   ```tsx
   // ✅ Good - simple, focused actions
   increment: () => set((state) => ({ count: state.count + 1 }))
   
   // ❌ Bad - complex logic in actions
   doComplexThing: () => {
     // 50 lines of complex logic
   }
   ```

4. **Use Middleware Appropriately**
   - `persist` - for data that should survive page reloads
   - `devtools` - for debugging (dev only)
   - `immer` - for complex nested state updates

## When to Use What

### Use TanStack Query When:

- ✅ Fetching data from an API
- ✅ Caching server responses
- ✅ Background data synchronization
- ✅ Pagination, infinite scroll
- ✅ Optimistic updates
- ✅ Automatic retries on failure
- ✅ Data that can become stale

**Examples:**
- User profiles
- Product lists
- Blog posts
- Comments
- Search results

### Use Zustand When:

- ✅ UI state (modals, sidebars, tabs)
- ✅ Form state (complex forms)
- ✅ User preferences (theme, language)
- ✅ Shopping cart
- ✅ Local-only data
- ✅ Global UI state

**Examples:**
- Theme (light/dark mode)
- Navigation state
- Modal open/closed
- Shopping cart
- Selected filters
- Current tab

### Don't Use Either When:

- ❌ Simple component-local state → Use `useState`
- ❌ Form state → Use form libraries (React Hook Form, Formik)
- ❌ URL state → Use Next.js router/searchParams

## Examples

### Complete Example: User Management

```tsx
// API hooks (src/lib/hooks/use-user.ts)
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query';
import { queryKeys } from '@/lib/query-client';

export function useUser(id: string) {
  return useQuery({
    queryKey: queryKeys.users.detail(id),
    queryFn: async () => {
      const res = await fetch(`/api/users/${id}`);
      if (!res.ok) throw new Error('Failed to fetch user');
      return res.json();
    },
  });
}

export function useUpdateUser() {
  const queryClient = useQueryClient();
  
  return useMutation({
    mutationFn: async ({ id, data }: { id: string; data: Partial<User> }) => {
      const res = await fetch(`/api/users/${id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify(data),
      });
      if (!res.ok) throw new Error('Failed to update user');
      return res.json();
    },
    onSuccess: (data) => {
      queryClient.setQueryData(queryKeys.users.detail(data.id), data);
      queryClient.invalidateQueries({ queryKey: queryKeys.users.lists() });
    },
  });
}

// Store (src/lib/store/user-store.ts)
import { create } from 'zustand';
import { persist } from 'zustand/middleware';

interface UserState {
  user: User | null;
  isAuthenticated: boolean;
  setUser: (user: User) => void;
  clearUser: () => void;
}

export const useUserStore = create<UserState>()(
  persist(
    (set) => ({
      user: null,
      isAuthenticated: false,
      setUser: (user) => set({ user, isAuthenticated: true }),
      clearUser: () => set({ user: null, isAuthenticated: false }),
    }),
    { name: 'user-storage' }
  )
);

// Component
function UserProfile({ userId }: { userId: string }) {
  // TanStack Query for server data
  const { data: user, isLoading } = useUser(userId);
  const updateUser = useUpdateUser();
  
  // Zustand for local auth state
  const setCurrentUser = useUserStore((state) => state.setUser);

  const handleUpdate = (updates: Partial<User>) => {
    updateUser.mutate(
      { id: userId, data: updates },
      {
        onSuccess: (updatedUser) => {
          setCurrentUser(updatedUser);
        },
      }
    );
  };

  if (isLoading) return <Spinner />;

  return (
    <div>
      <h1>{user.name}</h1>
      <button onClick={() => handleUpdate({ name: 'New Name' })}>
        Update Name
      </button>
    </div>
  );
}
```

### Complete Example: Shopping Cart

```tsx
// Store only (no server involved)
import { create } from 'zustand';
import { persist } from 'zustand/middleware';

interface CartItem {
  id: string;
  name: string;
  price: number;
  quantity: number;
}

interface CartState {
  items: CartItem[];
  addItem: (item: CartItem) => void;
  removeItem: (id: string) => void;
  updateQuantity: (id: string, quantity: number) => void;
  clearCart: () => void;
}

export const useCartStore = create<CartState>()(
  persist(
    (set) => ({
      items: [],
      addItem: (item) =>
        set((state) => {
          const existing = state.items.find((i) => i.id === item.id);
          if (existing) {
            return {
              items: state.items.map((i) =>
                i.id === item.id
                  ? { ...i, quantity: i.quantity + item.quantity }
                  : i
              ),
            };
          }
          return { items: [...state.items, item] };
        }),
      removeItem: (id) =>
        set((state) => ({
          items: state.items.filter((i) => i.id !== id),
        })),
      updateQuantity: (id, quantity) =>
        set((state) => ({
          items: state.items.map((i) =>
            i.id === id ? { ...i, quantity } : i
          ),
        })),
      clearCart: () => set({ items: [] }),
    }),
    { name: 'cart-storage' }
  )
);

// Selectors
export const selectCartTotal = (state: CartState) =>
  state.items.reduce((sum, item) => sum + item.price * item.quantity, 0);

export const selectCartCount = (state: CartState) =>
  state.items.reduce((sum, item) => sum + item.quantity, 0);

// Component
function ShoppingCart() {
  const items = useCartStore((state) => state.items);
  const removeItem = useCartStore((state) => state.removeItem);
  const total = useCartStore(selectCartTotal);
  const count = useCartStore(selectCartCount);

  return (
    <div>
      <h2>Cart ({count} items)</h2>
      {items.map((item) => (
        <div key={item.id}>
          <span>{item.name}</span>
          <span>{item.quantity}</span>
          <span>${item.price}</span>
          <button onClick={() => removeItem(item.id)}>Remove</button>
        </div>
      ))}
      <div>Total: ${total.toFixed(2)}</div>
    </div>
  );
}
```

## Resources

- [TanStack Query Docs](https://tanstack.com/query/latest)
- [Zustand Docs](https://github.com/pmndrs/zustand)
- [React Query vs Zustand](https://tkdodo.eu/blog/react-query-and-forms)
