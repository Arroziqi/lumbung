import type { Page } from '@playwright/test';
import { expectAccessible } from './support/a11y';
import { createHousehold } from './support/household';
import { formReady, newUser, openForm, register } from './support/identity';
import { jakartaDate, openEntry, seedTransactions } from './support/ledger';
import { expect, test } from './support/test';

// NFR-05 (WCAG 2.1 AA), testing strategy §6.1, ADR-0024: every screen of the UX spec is
// scanned with axe on both viewports, with data on it, plus the states a user reaches
// often (field errors, the entry sheet, an invitation link, an invalid invitation).

/** Waits until the screen's title is up and its queries have settled. */
async function settled(page: Page, title: string | RegExp) {
  await expect(page.getByRole('heading', { name: title, level: 1 })).toBeVisible();
  await page.waitForLoadState('networkidle');
}

/** Calls the API as the signed-in user of `page` (setup only). */
async function api(page: Page, method: string, path: string, body?: unknown) {
  await page.evaluate(async ({ method, path, body }) => {
    const r = await fetch('/api/v1/auth/refresh', { method: 'POST', headers: { 'X-Requested-With': 'pfa-web' } });
    const { access_token } = (await r.json()) as { access_token: string };
    const res = await fetch(`/api/v1${path}`, {
      method, headers: { Authorization: `Bearer ${access_token}`, 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
    if (res.status >= 300) throw new Error(`${method} ${path}: ${res.status} ${await res.text()}`);
  }, { method, path, body });
}

test.describe('accessibility, WCAG 2.1 AA (NFR-05)', () => {
  test('signed-out screens', async ({ page }) => {
    await openForm(page, '/login'); // S-01
    await expectAccessible(page, 'S-01 Masuk');
    await page.getByRole('button', { name: 'Masuk', exact: true }).click();
    await expect(page.getByText(/wajib|harus/i).first()).toBeVisible();
    await expectAccessible(page, 'S-01 Masuk with field errors');

    await openForm(page, '/register'); // S-02
    await expectAccessible(page, 'S-02 Daftar');
    await page.getByRole('button', { name: 'Daftar' }).click();
    await expect(page.getByText(/wajib|harus|minimal/i).first()).toBeVisible();
    await expectAccessible(page, 'S-02 Daftar with field errors');

    await openForm(page, '/forgot-password'); // S-17
    await expectAccessible(page, 'S-17 Lupa kata sandi');

    await page.goto('/reset-password?token=not-a-real-token');
    await page.waitForLoadState('networkidle');
    await expectAccessible(page, 'S-18 Atur ulang kata sandi, invalid link');

    await page.goto('/invite?token=not-a-real-token');
    await expect(page.getByRole('heading', { name: 'Undangan tidak berlaku' })).toBeVisible();
    await expectAccessible(page, 'S-03 Undangan, invalid');
  });

  test('household screens with data', async ({ page }, info) => {
    test.setTimeout(120_000);
    await register(page, newUser(info, 'a11y')); // S-04
    await formReady(page);
    await expectAccessible(page, 'S-04 Onboarding');
    const id = await createHousehold(page, 'Keluarga Ani');
    const h = `/h/${id}`;
    await page.waitForLoadState('networkidle');
    await expectAccessible(page, 'S-05 Ringkasan, empty');

    const month = jakartaDate().slice(0, 7);
    await api(page, 'PUT', `/households/${id}/budgets/${month}`, { amount: 3_000_000 });
    const [txId] = await seedTransactions(page, id, [
      { category: 'Belanja Dapur', date: jakartaDate(), name: 'Beras', amount: 75_000, description: 'Pasar pagi' },
      { category: 'Transportasi', date: jakartaDate(-1), name: 'Bensin', amount: 40_000 },
      { category: 'Makan & Minum', date: jakartaDate(-8), name: 'Teh', amount: 10_000 },
      { category: 'Makan & Minum', date: jakartaDate(-2), name: 'Teh', amount: 12_000 }, // a price badge on S-08 (BR-031)
    ]);

    await page.goto(`${h}/overview`); // S-05 with a week card, pace chart and categories
    await settled(page, 'Ringkasan');
    await expect(page.getByRole('link', { name: /Pasar pagi/ })).toBeVisible();
    await expectAccessible(page, 'S-05 Ringkasan');

    const sheet = await openEntry(page); // S-06 entry sheet, then its field errors
    await expectAccessible(page, 'S-06 Catat pengeluaran');
    await sheet.getByLabel('Kategori').click(); // M6 Select molecule, list open inside the sheet
    await expect(page.getByRole('listbox')).toBeVisible();
    await expectAccessible(page, 'S-06 category list open');
    await page.keyboard.press('Escape');
    await expect(page.getByRole('listbox')).toBeHidden();
    await sheet.getByRole('button', { name: 'Simpan' }).click();
    await expect(sheet.getByRole('alert').or(sheet.locator('[aria-invalid="true"]')).first()).toBeVisible();
    await expectAccessible(page, 'S-06 Catat pengeluaran with field errors');
    await sheet.getByRole('button', { name: 'Tulis atau tempel' }).click(); // MVP 2 text mode, then a draft with issues
    await expectAccessible(page, 'S-06 Tulis atau tempel');
    await sheet.getByLabel('Tulis atau tempel pengeluaran').fill('Teh 15k\nkopi 18k #b\n???');
    await sheet.getByRole('button', { name: 'Baca' }).click();
    await expect(sheet.getByText(/hal perlu dicek/)).toBeVisible();
    await expectAccessible(page, 'S-06 draft with issues and a price badge');
    await page.keyboard.press('Escape');
    await expect(sheet).toBeHidden();

    const screens: [string, string, string | RegExp][] = [
      ['S-08 Transaksi', `${h}/transactions`, 'Transaksi'],
      ['S-09 Detail transaksi', `${h}/transactions/${txId}`, /.+/],
      ['Anggaran (current month)', `${h}/budgets`, 'Anggaran'],
      ['S-10 Anggaran bulan', `${h}/budgets/${month}`, 'Anggaran'],
      ['S-11 Laporan mingguan', `${h}/reports/weekly`, 'Laporan mingguan'],
      ['S-12 Laporan bulanan', `${h}/reports/monthly/${month}`, 'Laporan bulanan'],
      ['Pengaturan', `${h}/settings`, 'Pengaturan'],
      ['S-14 Kategori', `${h}/settings/categories`, 'Kategori'],
      ['S-15 Rumah tangga', `${h}/settings/household`, 'Rumah tangga'],
      ['S-16 Profil', `${h}/settings/profile`, 'Profil'],
    ];
    for (const [screen, path, title] of screens) {
      await page.goto(path);
      await settled(page, title);
      await expectAccessible(page, screen);
    }

    await page.goto(`${h}/settings/members`); // S-13 members with a fresh invitation link
    await settled(page, /Anggota/);
    await page.getByRole('button', { name: 'Buat tautan undangan' }).click();
    await expect(page.getByRole('status', { name: 'Tautan undangan' })).toBeVisible();
    await expectAccessible(page, 'S-13 Anggota & undangan');
  });
});
