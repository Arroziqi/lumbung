import { expect, type Page } from '@playwright/test';

// Steps shared by the ledger journeys (manual test scenarios §3, MT-LG-*).

export const DEFAULT_CATEGORIES = [
  'Makan & Minum', 'Belanja Dapur', 'Transportasi', 'Kebutuhan Rumah', 'Tagihan & Utilitas',
  'Kesehatan', 'Hiburan', 'Belanja', 'Lainnya',
];

/** Pengaturan → Kategori (S-14). */
export async function openCategories(page: Page) {
  await page.getByRole('banner').getByRole('link', { name: 'Pengaturan' }).click();
  await page.getByRole('link', { name: 'Kategori' }).click();
  await expect(page.getByRole('heading', { name: 'Kategori', level: 1 })).toBeVisible();
}

/** AC-003-2: the nine defaults, in order, marked Bawaan. */
export async function expectDefaultCategories(page: Page) {
  const active = page.getByRole('region', { name: /Kategori aktif/ }).getByRole('listitem');
  await expect(active).toHaveCount(DEFAULT_CATEGORIES.length);
  for (const [i, name] of DEFAULT_CATEGORIES.entries()) {
    await expect(active.nth(i)).toContainText(name);
    await expect(active.nth(i)).toContainText('Bawaan');
  }
}

/** A date in Asia/Jakarta (the households of the tests), `days` from today. */
export function jakartaDate(days = 0): string {
  const d = new Date(Date.now() + days * 86_400_000);
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Jakarta', year: 'numeric', month: '2-digit', day: '2-digit' }).format(d);
}

/** Opens S-06 with "+ Catat" from the current page. */
export async function openEntry(page: Page) {
  await page.getByRole('button', { name: '+ Catat' }).click();
  const sheet = page.getByRole('dialog', { name: 'Catat pengeluaran' });
  await expect(sheet).toBeVisible();
  return sheet;
}
