import { expect, type Page } from '@playwright/test';
import { TEST_CLOCK_MS } from './clock';

// Steps shared by the ledger journeys (manual test scenarios §3, MT-LG-*).

export const DEFAULT_CATEGORIES = [
  'Makan & Minum', 'Belanja Dapur', 'Transportasi', 'Kebutuhan Rumah', 'Tagihan & Utilitas',
  'Kesehatan', 'Hiburan', 'Belanja', 'Lainnya',
];

/** Pengaturan → Kategori (S-14). */
export async function openCategories(page: Page) {
  await page.getByRole('navigation', { name: 'Navigasi rumah tangga' }).getByRole('link', { name: 'Pengaturan' }).click();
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

/** A date in Asia/Jakarta (the households of the tests), `days` from the E2E date (clock.ts). */
export function jakartaDate(days = 0): string {
  const d = new Date(TEST_CLOCK_MS + days * 86_400_000);
  return new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Jakarta', year: 'numeric', month: '2-digit', day: '2-digit' }).format(d);
}

/** Opens S-06 with "+ Catat" from the current page. */
export async function openEntry(page: Page) {
  await page.getByRole('button', { name: '+ Catat' }).click();
  const sheet = page.getByRole('dialog', { name: 'Catat pengeluaran' });
  await expect(sheet).toBeVisible();
  return sheet;
}

export interface SeedTx {
  category: string;
  date: string;
  name: string;
  amount: number;
  description?: string;
}

/**
 * Records transactions through the API as the signed-in user of `page` (setup for list,
 * edit and delete journeys; recording through the form is covered by US-009/E2E-03).
 * Returns the created transaction IDs.
 */
export async function seedTransactions(page: Page, householdId: string, txs: SeedTx[]): Promise<string[]> {
  return page.evaluate(async ({ householdId, txs }) => {
    const r = await fetch('/api/v1/auth/refresh', { method: 'POST', headers: { 'X-Requested-With': 'pfa-web' } });
    const { access_token } = (await r.json()) as { access_token: string };
    const auth = { Authorization: `Bearer ${access_token}`, 'Content-Type': 'application/json' };
    const cats = (await (await fetch(`/api/v1/households/${householdId}/categories`, { headers: auth })).json()) as { data: { id: string; name: string }[] };
    const idOf = (name: string) => cats.data.find((c) => c.name === name)?.id;
    const out: string[] = [];
    for (const t of txs) {
      const res = await fetch(`/api/v1/households/${householdId}/transactions`, {
        method: 'POST', headers: auth,
        body: JSON.stringify({ category_id: idOf(t.category), transaction_date: t.date, description: t.description ?? null, items: [{ name: t.name, quantity: '1', line_total: t.amount }] }),
      });
      if (res.status !== 201) throw new Error(`seed failed: ${res.status} ${await res.text()}`);
      out.push(((await res.json()) as { id: string }).id);
    }
    return out;
  }, { householdId, txs });
}

/** Header → Transaksi (S-08). */
export async function openHistory(page: Page) {
  await page.getByRole('navigation', { name: 'Navigasi rumah tangga' }).getByRole('link', { name: 'Transaksi', exact: true }).click();
  await expect(page.getByRole('heading', { name: 'Transaksi', level: 1 })).toBeVisible();
}
