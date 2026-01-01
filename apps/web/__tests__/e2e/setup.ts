/* eslint-disable react-hooks/rules-of-hooks */
import { test as base, Page } from '@playwright/test';

interface SupabaseFixtures {
  mockSupabaseAuth: Page;
  mockSupabaseDb: Page;
}

/**
 * Extended test fixture with common Supabase mocking utilities
 * Use this when you need to mock Supabase auth or database calls
 */
export const test = base.extend<SupabaseFixtures>({
  // Mock successful Supabase auth
  mockSupabaseAuth: async ({ page }, useFixture) => {
    await page.route('**/auth/v1/**', route => {
      const url = route.request().url();

      if (url.includes('/token')) {
        // Mock successful login
        route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify({
            access_token: 'mock-access-token',
            token_type: 'bearer',
            expires_in: 3600,
            refresh_token: 'mock-refresh-token',
            user: {
              id: 'mock-user-id',
              email: 'test@example.com',
            },
          }),
        });
      } else if (url.includes('/user')) {
        // Mock user session
        route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify({
            id: 'mock-user-id',
            email: 'test@example.com',
          }),
        });
      } else {
        route.continue();
      }
    });

    await useFixture(page);
  },

  // Mock Supabase database calls
  mockSupabaseDb: async ({ page }, useFixture) => {
    await page.route('**/rest/v1/**', route => {
      // Mock successful database queries
      route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify([]),
      });
    });

    await useFixture(page);
  },
});

export { expect } from '@playwright/test';
