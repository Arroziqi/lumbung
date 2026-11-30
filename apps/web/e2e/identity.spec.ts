import { expect, test } from '@playwright/test';
import { expectOnLogin, expectSignedIn, formReady, login, newUser, openForm, register } from './support/identity';
import { latestEmailTo, resetLinkFrom } from './support/mailpit';

// Identity journeys of the E2E smoke run (testing strategy §6, §8; ADR-0020).
// Scenario IDs (MT-ID-*) refer to docs/08-quality/manual-test-scenarios.md §1.

test.describe('identity', () => {
  test('E2E-01 (identity part): register → signed in; stays signed in after reload; log out; log in', async ({ page }, info) => {
    // E2E-01 continues with "create household → default categories visible" once M1/M2
    // exist; until then registration lands on the signed-in placeholder home.
    const user = newUser(info, 'reg');

    await page.goto('/');
    await expectOnLogin(page); // MT-ID-01

    await register(page, user); // MT-ID-04, AC-001-1

    await page.reload(); // MT-ID-10, AC-002-3: the refresh cookie restores the session
    await expectSignedIn(page, user);

    await page.getByRole('button', { name: 'Keluar' }).click(); // MT-ID-12, AC-002-4
    await expectOnLogin(page);
    await page.goto('/');
    await expectOnLogin(page);

    await login(page, user.email, 'salah12345'); // MT-ID-07, AC-002-2
    await expect(page.getByText('Email atau kata sandi salah.')).toBeVisible();

    await login(page, user.email, user.password); // MT-ID-09, AC-002-1
    await expectSignedIn(page, user);
  });

  test('E2E-09: forgot password → reset link from Mailpit → new password works, old session signed out', async ({ page, browser }, info) => {
    const user = newUser(info, 'reset');
    await register(page, user); // the "old session" (MT-ID-17)

    const other = await browser.newContext();
    try {
      const device = await other.newPage();
      await openForm(device, '/login');
      await device.getByRole('link', { name: 'Lupa kata sandi?' }).click();
      await expect(device).toHaveURL('/forgot-password');
      await formReady(device);
      await device.getByLabel('Email', { exact: true }).fill(user.email);
      await device.getByRole('button', { name: 'Kirim tautan' }).click();
      await expect(device.getByRole('heading', { name: 'Cek email kamu' })).toBeVisible(); // MT-ID-16

      const email = await latestEmailTo(user.email);
      expect(email.Subject).toBe('Atur ulang kata sandi Lumbung'); // AC-022-1
      const link = resetLinkFrom(email);

      await device.goto(link);
      await expect(device.getByRole('heading', { name: 'Buat kata sandi baru' })).toBeVisible();
      await expect(device).toHaveURL('/reset-password'); // MT-ID-18: token removed from the address bar
      await formReady(device);
      await device.getByLabel('Kata sandi baru').fill('barubaru123');
      await device.getByLabel('Ulangi kata sandi').fill('barubaru123');
      await device.getByRole('button', { name: 'Simpan kata sandi' }).click();
      await expect(device.getByRole('heading', { name: 'Kata sandi diganti' })).toBeVisible(); // MT-ID-20

      await page.reload(); // MT-ID-21, AC-022-4: the old session is signed out
      await expectOnLogin(page);

      await login(device, user.email, user.password); // MT-ID-22, AC-022-3
      await expect(device.getByText('Email atau kata sandi salah.')).toBeVisible();
      await login(device, user.email, 'barubaru123');
      await expectSignedIn(device, user);
    } finally {
      await other.close();
    }
  });
});
