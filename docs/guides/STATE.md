# State Management Guide

Quick guide to state management in Ryva using TanStack Query and Zustand.

## Overview

- **TanStack Query** - For API data (fetching, caching, syncing)
- **Zustand** - For UI state (modals, theme, local data)

## TanStack Query

For fetching and mutating server data.

### Basic Query

```tsx
import { useQuery } from '@tanstack/react-query';

function UserProfile({ userId }: { userId: string }) {
  const { data, isLoading, error } = useQuery({
    queryKey: ['users', userId],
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

### Basic Mutation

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
      queryClient.invalidateQueries({ queryKey: ['users'] });
    },
  });

  return (
    <form onSubmit={e => createUser.mutate(formData)}>
      {createUser.isPending && <div>Creating...</div>}
      {createUser.isError && <div>Error: {createUser.error.message}</div>}
      {/* form fields */}
    </form>
  );
}
```

## Zustand

For client-side state.

### Basic Store

```tsx
import { create } from 'zustand';

interface CounterState {
  count: number;
  increment: () => void;
  decrement: () => void;
}

export const useCounterStore = create<CounterState>(set => ({
  count: 0,
  increment: () => set(state => ({ count: state.count + 1 })),
  decrement: () => set(state => ({ count: state.count - 1 })),
}));
```

### Using a Store

```tsx
function Counter() {
  const count = useCounterStore(state => state.count);
  const increment = useCounterStore(state => state.increment);

  return (
    <div>
      <p>Count: {count}</p>
      <button onClick={increment}>+</button>
    </div>
  );
}
```

### Store with Persistence

```tsx
import { create } from 'zustand';
import { persist } from 'zustand/middleware';

interface ThemeState {
  theme: 'light' | 'dark';
  toggleTheme: () => void;
}

export const useThemeStore = create<ThemeState>()(
  persist(
    set => ({
      theme: 'light',
      toggleTheme: () => set(state => ({ theme: state.theme === 'light' ? 'dark' : 'light' })),
    }),
    { name: 'theme-storage' }
  )
);
```

## When to Use What

### TanStack Query

Use for server data:

- User profiles, product lists, blog posts
- Anything fetched from an API
- Data that needs caching or background updates

### Zustand

Use for UI state:

- Theme, modals, sidebars
- Shopping cart
- User preferences
- Any local-only data

### Neither

- Simple component state → `useState`
- Forms → React Hook Form
- URL state → Next.js router

## Resources

- [TanStack Query Docs](https://tanstack.com/query/latest)
- [Zustand Docs](https://github.com/pmndrs/zustand)
