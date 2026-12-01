import { expect, type Locator, type Page, type TestInfo } from '@playwright/test';

// Test data and steps shared by the identity journeys. Made-up accounts only
// (manual test scenarios §0): every test gets its own email so tests never share state
// and the per-email rate limits never carry over between tests.

export interface TestUser {
  fullName: string;
  email: string;
  password: string;
}

export function newUser(info: TestInfo, label: string): TestUser {
  const id = `${Date.now().toString(36)}${Math.random().toString(36).slice(2, 6)}`;
  return {
    fullName: 'Ani Lestari',
    email: `e2e-${label}-${info.project.name}-${id}@mail.test`,
    password: 'rahasia123',
  };
}

/**
 * Waits until React has hydrated the page's form. Typing into server-rendered inputs
 * before hydration is lost, and submitting then posts a native form.
 */
export async function formReady(page: Page) {
  await page.locator('form').first().waitFor();
  await page.waitForFunction(() => {
    const form = document.querySelector('form');
    return !!form && Object.keys(form).some((k) => k.startsWith('__reactProps'));
  });
}

/** Opens a form page and waits until it is interactive. */
export async function openForm(page: Page, path: string) {
  await page.goto(path);
  await formReady(page);
}

/** S-02 Daftar (US-001) → signed in; a new user has no household yet, so S-04 Onboarding (AC-001-1). */
export async function register(page: Page, user: TestUser) {
  await openForm(page, '/register');
  await page.getByLabel('Nama lengkap').fill(user.fullName);
  await page.getByLabel('Email', { exact: true }).fill(user.email);
  await page.getByLabel('Kata sandi', { exact: true }).fill(user.password);
  await page.getByRole('button', { name: 'Daftar' }).click();
  await expectOnboarding(page, user);
}

/** S-01 Masuk (US-002). */
export async function login(page: Page, email: string, password: string) {
  await openForm(page, '/login');
  await page.getByLabel('Email', { exact: true }).fill(email);
  await page.getByLabel('Kata sandi', { exact: true }).fill(password);
  await page.getByRole('button', { name: 'Masuk', exact: true }).click();
}

/** Signed in without a household: S-04 Onboarding greets the user (OQ-11). */
export async function expectOnboarding(page: Page, user: TestUser) {
  await expect(page).toHaveURL('/onboarding');
  await expect(page.getByRole('heading', { name: `Halo, ${user.fullName}` })).toBeVisible();
}

/** Pengaturan → Keluar (M6: the only place to log out). */
export async function logout(page: Page) {
  await page.getByRole('navigation', { name: 'Navigasi rumah tangga' }).getByRole('link', { name: 'Pengaturan' }).click();
  await page.getByRole('main').getByRole('button', { name: 'Keluar', exact: true }).click();
}

/** Picks an option in a Select molecule (M6: a listbox, not a native <select>). */
export async function choose(page: Page, field: Locator, option: string) {
  await field.click();
  await page.getByRole('option', { name: option, exact: true }).click();
  await expect(field).toHaveText(option);
}

export async function expectOnLogin(page: Page) {
  await expect(page).toHaveURL('/login');
  await expect(page.getByRole('heading', { name: 'Masuk', exact: true })).toBeVisible();
}
