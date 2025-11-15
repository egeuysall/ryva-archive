import { test, expect } from '@playwright/test';

test.describe('Waitlist Page', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/');
    await page.waitForLoadState('networkidle');
  });

  test('displays all page elements correctly', async ({ page }) => {
    await expect(page.getByAltText('Ryva logo')).toBeVisible();
    await expect(page.getByRole('heading', { name: /stop losing focus/i })).toBeVisible();
    await expect(page.getByLabel('Name')).toBeVisible();
    await expect(page.getByLabel('Email')).toBeVisible();
    await expect(page.getByRole('button', { name: /get early access/i })).toBeVisible();
  });

  test('validates form and enables button with valid input', async ({ page }) => {
    const submitButton = page.getByRole('button', { name: /get early access/i });

    // Initially disabled (form is invalid)
    await expect(submitButton).toBeDisabled();

    // Fill valid input
    await page.getByLabel('Name').fill('John Doe');
    await page.getByLabel('Email').fill('john@example.com');

    // Button should be enabled
    await expect(submitButton).toBeEnabled();
  });

  test('successfully joins waitlist', async ({ page }) => {
    await page.route('**/v1/waitlist', route =>
      route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          success: true,
          data: { message: 'Successfully joined!', position: 42 },
        }),
      })
    );

    await page.getByLabel('Name').fill('John Doe');
    await page.getByLabel('Email').fill('john@example.com');
    await page.getByRole('button', { name: /get early access/i }).click();

    await expect(page.getByRole('heading', { name: /you're in/i })).toBeVisible();
    await expect(page.getByText(/#42/i)).toBeVisible();
  });

  test('shows error toast on API failure', async ({ page }) => {
    await page.route('**/v1/waitlist', route =>
      route.fulfill({
        status: 400,
        contentType: 'application/json',
        body: JSON.stringify({
          success: false,
          error: { code: 'DUPLICATE_EMAIL', message: 'Email already registered' },
        }),
      })
    );

    await page.getByLabel('Name').fill('John Doe');
    await page.getByLabel('Email').fill('duplicate@example.com');
    await page.getByRole('button', { name: /get early access/i }).click();

    await expect(page.getByText(/email already registered/i)).toBeVisible();
  });
});
