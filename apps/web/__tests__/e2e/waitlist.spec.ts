import { test, expect } from '@playwright/test';

test.describe('Waitlist Page', () => {
  test.beforeEach(async ({ page }) => {
    await page.goto('/');
  });

  test('should display waitlist page with all elements', async ({ page }) => {
    // Check logo
    await expect(page.getByAltText('Ryva logo')).toBeVisible();

    // Check badge
    await expect(page.getByText('Coming Soon')).toBeVisible();

    // Check heading
    await expect(page.getByRole('heading', { name: /join the waitlist for ryva/i })).toBeVisible();

    // Check description
    await expect(page.getByText(/your projects. one workspace/i)).toBeVisible();

    // Check form fields
    await expect(page.getByLabel(/name/i)).toBeVisible();
    await expect(page.getByLabel(/email/i)).toBeVisible();
    await expect(page.getByRole('button', { name: /join the waitlist/i })).toBeVisible();

    // Check waitlist stats
    await expect(page.getByText(/500\+.*people on the waitlist/i)).toBeVisible();
  });

  test('should show validation errors for invalid input', async ({ page }) => {
    const nameField = page.getByLabel(/name/i);
    const emailField = page.getByLabel(/email/i);
    const submitButton = page.getByRole('button', { name: /join the waitlist/i });

    // Button should be disabled with empty fields
    await expect(submitButton).toBeDisabled();

    // Test that button remains disabled with invalid email
    await nameField.fill('John Doe');
    await emailField.fill('invalid-email');

    // Button should still be disabled with invalid email format
    // (react-hook-form validates and prevents submission)
    await expect(submitButton).toBeDisabled();

    // Fill with valid email to enable the button
    await emailField.fill('valid@example.com');

    // Now button should be enabled with valid input
    await expect(submitButton).toBeEnabled();
  });

  test('should successfully join waitlist', async ({ page }) => {
    // Mock the API response
    await page.route('**/v1/waitlist', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          success: true,
          data: {
            message: 'Successfully joined the waitlist!',
            position: 42,
          },
        }),
      });
    });

    // Fill form
    await page.getByLabel(/name/i).fill('John Doe');
    await page.getByLabel(/email/i).fill('john@example.com');

    // Submit
    await page.getByRole('button', { name: /join the waitlist/i }).click();

    // Check success message
    await expect(page.getByText("You're on the list!")).toBeVisible();
    await expect(page.getByText(/#42/)).toBeVisible();
    await expect(page.getByText(/john@example\.com/i)).toBeVisible();

    // Check that form is hidden
    await expect(page.getByLabel(/name/i)).not.toBeVisible();
    await expect(page.getByLabel(/email/i)).not.toBeVisible();

    // Check reset button appears
    await expect(page.getByRole('button', { name: /join with a different email/i })).toBeVisible();
  });

  test('should handle API errors gracefully', async ({ page }) => {
    // Mock API error
    await page.route('**/v1/waitlist', async route => {
      await route.fulfill({
        status: 400,
        contentType: 'application/json',
        body: JSON.stringify({
          success: false,
          error: {
            code: 'DUPLICATE_EMAIL',
            message: 'Email already registered',
          },
        }),
      });
    });

    // Fill and submit form
    await page.getByLabel(/name/i).fill('John Doe');
    await page.getByLabel(/email/i).fill('duplicate@example.com');
    await page.getByRole('button', { name: /join the waitlist/i }).click();

    // Should show error toast (sonner)
    await expect(page.getByText(/email already registered/i)).toBeVisible();

    // Form should still be visible
    await expect(page.getByLabel(/name/i)).toBeVisible();
    await expect(page.getByLabel(/email/i)).toBeVisible();
  });

  test('should reset form when clicking "Join with a different email"', async ({ page }) => {
    // Mock successful join
    await page.route('**/v1/waitlist', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          success: true,
          data: {
            message: 'Successfully joined!',
            position: 10,
          },
        }),
      });
    });

    // Join waitlist
    await page.getByLabel(/name/i).fill('First User');
    await page.getByLabel(/email/i).fill('first@example.com');
    await page.getByRole('button', { name: /join the waitlist/i }).click();

    // Wait for success
    await expect(page.getByText("You're on the list!")).toBeVisible();

    // Click reset
    await page.getByRole('button', { name: /join with a different email/i }).click();

    // Form should be visible again
    await expect(page.getByLabel(/name/i)).toBeVisible();
    await expect(page.getByLabel(/email/i)).toBeVisible();
    await expect(page.getByRole('button', { name: /join the waitlist/i })).toBeVisible();

    // Success message should be hidden
    await expect(page.getByText("You're on the list!")).not.toBeVisible();
  });

  test('should persist state after page reload', async ({ page }) => {
    // Mock successful join
    await page.route('**/v1/waitlist', async route => {
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          success: true,
          data: {
            message: 'Successfully joined!',
            position: 99,
          },
        }),
      });
    });

    // Join waitlist
    await page.getByLabel(/name/i).fill('Persistent User');
    await page.getByLabel(/email/i).fill('persist@example.com');
    await page.getByRole('button', { name: /join the waitlist/i }).click();

    // Wait for success
    await expect(page.getByText("You're on the list!")).toBeVisible();

    // Reload page
    await page.reload();

    // Success message should still be visible
    await expect(page.getByText("You're on the list!")).toBeVisible();
    await expect(page.getByText(/#99/)).toBeVisible();
    await expect(page.getByText(/persist@example\.com/i)).toBeVisible();
  });

  test('should be responsive on mobile', async ({ page }) => {
    // Set mobile viewport
    await page.setViewportSize({ width: 375, height: 667 });

    // Check all elements are still visible
    await expect(page.getByAltText('Ryva logo')).toBeVisible();
    await expect(page.getByRole('heading', { name: /join the waitlist for ryva/i })).toBeVisible();
    await expect(page.getByLabel(/name/i)).toBeVisible();
    await expect(page.getByLabel(/email/i)).toBeVisible();
    await expect(page.getByRole('button', { name: /join the waitlist/i })).toBeVisible();
  });

  test('should have proper focus management', async ({ page }) => {
    // Name field should be autofocused
    const nameField = page.getByLabel(/name/i);
    await expect(nameField).toBeFocused();

    // Tab to email field
    await page.keyboard.press('Tab');
    const emailField = page.getByLabel(/email/i);
    await expect(emailField).toBeFocused();

    // Fill valid data to enable the button
    await nameField.fill('John Doe');
    await emailField.fill('john@example.com');

    // Focus the submit button directly (Tab behavior varies by browser)
    const submitButton = page.getByRole('button', { name: /join the waitlist/i });
    await submitButton.focus();
    await expect(submitButton).toBeFocused();
  });

  test('should show loading state during submission', async ({ page }) => {
    // Mock slow API response
    await page.route('**/v1/waitlist', async route => {
      await new Promise(resolve => setTimeout(resolve, 1000));
      await route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({
          success: true,
          data: { message: 'Success', position: 1 },
        }),
      });
    });

    // Fill and submit
    await page.getByLabel(/name/i).fill('Test User');
    await page.getByLabel(/email/i).fill('test@example.com');
    await page.getByRole('button', { name: /join the waitlist/i }).click();

    // Check loading state
    await expect(page.getByText(/joining/i)).toBeVisible();
    await expect(page.getByLabel(/name/i)).toBeDisabled();
    await expect(page.getByLabel(/email/i)).toBeDisabled();
  });
});
