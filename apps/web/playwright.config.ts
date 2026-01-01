import { defineConfig, devices } from '@playwright/test';

/**
 * Playwright configuration optimized for speed and reliability
 * See https://playwright.dev/docs/test-configuration
 */
export default defineConfig({
  testDir: './__tests__/e2e',

  /* Run tests in parallel for maximum speed */
  fullyParallel: true,

  /* Fail the build on CI if you accidentally left test.only */
  forbidOnly: !!process.env.CI,

  /* Retry failed tests on CI only */
  retries: process.env.CI ? 1 : 0,

  /* Use more workers on CI for parallel execution */
  workers: process.env.CI ? 2 : undefined,

  /* Timeout settings - keep tests fast */
  timeout: 30 * 1000, // 30s per test
  expect: {
    timeout: 5 * 1000, // 5s for assertions
  },

  /* Reporter configuration */
  reporter: process.env.CI
    ? [['github'], ['list']]
    : [['html', { outputFolder: '__tests__/e2e/reports' }], ['list']],

  /* Shared test settings */
  use: {
    baseURL: process.env.PLAYWRIGHT_BASE_URL || 'http://localhost:3000',

    /* Only capture traces on retry to save time */
    trace: 'on-first-retry',
    screenshot: 'only-on-failure',

    /* Disable video to speed up tests */
    video: 'off',

    /* Faster navigation */
    actionTimeout: 10 * 1000,
    navigationTimeout: 15 * 1000,
  },

  /* Optimize for CI - only run chromium */
  projects: process.env.CI
    ? [
        {
          name: 'chromium',
          use: {
            ...devices['Desktop Chrome'],
            /* Disable animations for faster tests */
            viewport: { width: 1280, height: 720 },
          },
        },
      ]
    : [
        {
          name: 'chromium',
          use: { ...devices['Desktop Chrome'] },
        },
        {
          name: 'Mobile Chrome',
          use: { ...devices['Pixel 5'] },
        },
      ],

  /* Local dev server configuration */
  webServer: {
    command: 'pnpm dev',
    url: 'http://localhost:3000',
    reuseExistingServer: !process.env.CI,
    timeout: 120 * 1000,
    stdout: 'ignore',
    stderr: 'pipe',
    env: {
      NODE_NO_WARNINGS: '1',
      // Use mock Supabase credentials for E2E tests
      NEXT_PUBLIC_SUPABASE_URL: 'https://mock-project.supabase.co',
      NEXT_PUBLIC_SUPABASE_ANON_KEY: 'mock-anon-key-for-e2e-tests',
    },
  },
});
