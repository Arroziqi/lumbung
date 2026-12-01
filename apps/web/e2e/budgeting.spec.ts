import { createHousehold } from './support/household';
import { newUser, register } from './support/identity';
import { jakartaDate, seedTransactions } from './support/ledger';
import { expect, test } from './support/test';
import type { Locator, Page } from '@playwright/test';

// Budget journeys (testing strategy §6; manual test scenarios §4, MT-BG-*).

const rupiah = (s: string) => Number(s.replace(/\D/g, ''));

/** The weekly rows of S-10 as { status, target }; target is null when untracked. */
async function weekRows(weeks: Locator) {
  const rows = weeks.locator('tbody tr');
  await expect(rows.first()).toBeVisible();
  const out: { status: string; target: number | null }[] = [];
  for (const row of await rows.all()) {
    const target = (await row.locator('td').nth(1).textContent()) ?? '';
    out.push({ status: ((await row.locator('td').last().textContent()) ?? '').trim(), target: /Rp/.test(target) ? rupiah(target) : null });
  }
  return out;
}

/** The period ("YYYY-MM") of the household's only budget, as the server sees today. */
async function onlyBudgetPeriod(page: Page, householdId: string, year: number): Promise<string> {
  return page.evaluate(async ({ householdId, year }) => {
    const r = await fetch('/api/v1/auth/refresh', { method: 'POST', headers: { 'X-Requested-With': 'pfa-web' } });
    const { access_token } = (await r.json()) as { access_token: string };
    const res = await fetch(`/api/v1/households/${householdId}/budgets?year=${year}`, { headers: { Authorization: `Bearer ${access_token}` } });
    const { data } = (await res.json()) as { data: { period: string }[] };
    if (data.length !== 1) throw new Error(`expected one budget, got ${data.length}`);
    return data[0]!.period;
  }, { householdId, year });
}

test.describe('budgeting', () => {
  test('E2E-05: owner sets budget → targets visible; changes budget → revision listed; next month suggests the last amount', async ({ page }, info) => {
    await register(page, newUser(info, 'budget'));
    await createHousehold(page, 'Keluarga Ani');
    await page.getByRole('banner').getByRole('link', { name: 'Anggaran' }).click(); // MT-BG-01
    await expect(page.getByRole('heading', { name: 'Anggaran', level: 1 })).toBeVisible();
    await expect(page.getByRole('heading', { name: /^Belum ada anggaran untuk / })).toBeVisible();

    // Next month: a future period, so every week is planned (BR-006, TV-001 kind).
    await page.getByRole('link', { name: 'Bulan berikutnya' }).click();
    await page.getByRole('button', { name: 'Atur anggaran' }).click(); // AC-015-1
    await page.getByLabel('Anggaran bulan ini').fill('3jt');
    await expect(page.getByText('= Rp3.000.000')).toBeVisible();
    await page.getByRole('button', { name: 'Simpan' }).click();
    await expect(page.getByText('Anggaran disimpan.')).toBeVisible();
    const weeks = page.getByRole('region', { name: 'Target per minggu' });
    await expect(page.getByLabel('Jumlah anggaran')).toHaveText('Rp3.000.000');
    await expect(weeks.getByLabel('Total target')).toHaveText('Rp3.000.000'); // Σ targets = budget (BR-009)
    const rows = weeks.locator('tbody tr');
    expect(await rows.count()).toBeGreaterThanOrEqual(4);
    for (const status of await rows.locator('td:last-child').allTextContents()) expect(status).toBe('Akan datang');

    await page.getByRole('button', { name: 'Ubah' }).click(); // MT-BG-03, US-017
    await page.getByLabel('Anggaran bulan ini').fill('3.600.000');
    await page.getByLabel('Alasan perubahan (opsional)').fill('Gaji naik');
    await page.getByRole('button', { name: 'Simpan' }).click();
    await expect(page.getByLabel('Jumlah anggaran')).toHaveText('Rp3.600.000');
    await expect(weeks.getByLabel('Total target')).toHaveText('Rp3.600.000'); // a future month redistributes all weeks (BR-007)
    const history = page.getByRole('region', { name: 'Riwayat anggaran' }).getByRole('listitem');
    await expect(history).toHaveCount(2); // AC-017-2
    await expect(history.first()).toContainText('Rp3.600.000');
    await expect(history.first()).toContainText('Revisi 2');
    await expect(history.first()).toContainText('“Gaji naik”');
    await expect(history.last()).toContainText('Revisi 1');

    await page.getByRole('button', { name: 'Ubah' }).click(); // AC-017-3: same amount → no revision
    await page.getByRole('button', { name: 'Simpan' }).click();
    await expect(page.getByText('Anggaran disimpan.')).toBeVisible();
    await expect(history).toHaveCount(2);

    await page.getByRole('link', { name: 'Bulan berikutnya' }).click(); // AC-015-2: last month's amount suggested
    await page.getByRole('button', { name: 'Atur anggaran (usul: Rp3.600.000)' }).click();
    await expect(page.getByLabel('Anggaran bulan ini')).toHaveValue('3600000');

    // This month: the week containing today is current (BR-005).
    await page.getByRole('banner').getByRole('link', { name: 'Anggaran' }).click();
    await page.getByRole('button', { name: 'Atur anggaran' }).click();
    await page.getByLabel('Anggaran bulan ini').fill('2jt');
    await page.getByRole('button', { name: 'Simpan' }).click();
    await expect(weeks.getByText('Berjalan', { exact: true })).toHaveCount(1); // MT-BG-02
  });

  test('AC-011-4: raising a backdated expense lowers only the later weeks; closed and current targets stay', async ({ page }, info) => {
    await register(page, newUser(info, 'koreksi'));
    const householdId = await createHousehold(page, 'Keluarga Ani');
    await page.getByRole('banner').getByRole('link', { name: 'Anggaran' }).click();
    await page.getByRole('button', { name: 'Atur anggaran' }).click();
    await page.getByLabel('Anggaran bulan ini').fill('10jt');
    await page.getByRole('button', { name: 'Simpan' }).click();
    await expect(page.getByText('Anggaran disimpan.')).toBeVisible();
    const weeks = page.getByRole('region', { name: 'Target per minggu' });

    // Dates depend on today: this month needs an earlier (closed) week and a later one.
    const created = await weekRows(weeks);
    test.skip(!created.some((w) => w.status === 'Selesai'), 'today is in the first week of the month: no earlier week to correct');
    test.skip(!created.some((w) => w.status === 'Akan datang'), 'today is in the last week of the month: no later week to rebalance');

    // An expense dated on the 1st (a closed week) exists; then its amount is raised.
    const period = await onlyBudgetPeriod(page, householdId, Number(jakartaDate().slice(0, 4)));
    const [id] = await seedTransactions(page, householdId, [{ category: 'Makan & Minum', date: `${period}-01`, name: 'Beras', amount: 100_000 }]);
    await page.reload();
    const before = await weekRows(weeks);
    await page.goto(`/h/${householdId}/transactions/${id}`);
    await page.getByRole('button', { name: 'Ubah' }).click(); // MT-BG-11, AC-011-4
    const sheet = page.getByRole('dialog', { name: 'Ubah transaksi' });
    await sheet.getByLabel('Harga').fill('200k');
    await sheet.getByRole('button', { name: 'Simpan perubahan' }).click();
    await expect(page.getByText('Perubahan disimpan.')).toBeVisible();

    await page.getByRole('banner').getByRole('link', { name: 'Anggaran' }).click();
    await expect(weeks.locator('tbody tr')).toHaveCount(before.length);
    const after = await weekRows(weeks);
    let planned = 0;
    for (const [i, w] of after.entries()) {
      expect(w.status).toBe(before[i]!.status);
      if (w.status === 'Akan datang') {
        expect(w.target!).toBeLessThanOrEqual(before[i]!.target!);
        planned += before[i]!.target! - w.target!;
      } else {
        expect(w.target, `${w.status} week ${i + 1} keeps its target`).toBe(before[i]!.target); // SRS-BUD-005
      }
    }
    expect(planned).toBe(100_000); // the raise comes out of the later weeks only (BR-007)
  });
});
