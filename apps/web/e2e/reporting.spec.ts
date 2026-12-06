import type { Page } from '@playwright/test';
import { createHousehold } from './support/household';
import { expectAccessible } from './support/a11y';
import { choose, newUser, register } from './support/identity';
import { jakartaDate, openEntry, seedTransactions } from './support/ledger';
import { expect, test } from './support/test';

// Overview journeys (testing strategy §6 E2E-02; manual test scenarios §5, MT-RP-*).
// Expected figures are read from the API, so the journeys hold for any E2E_TEST_CLOCK;
// the arithmetic itself is covered by the reporting domain and integration tests.

const rp = (n: number) => `${n < 0 ? '−' : ''}Rp${Math.abs(n).toLocaleString('id-ID')}`;

interface Dash {
  period: string;
  month: { actual_amount: number; budget_amount: number | null; remaining_amount: number | null };
  pace: { planned_to_date: number | null; actual_to_date: number };
  current_week: { target_amount: number | null; actual_amount: number; remaining_target: number | null; difference: number | null; over_target: boolean };
  week_change: { amount: number; percent: number | null };
}

/** GET /dashboard as the signed-in user of `page`. */
async function dashboard(page: Page, householdId: string): Promise<Dash> {
  return page.evaluate(async (householdId) => {
    const r = await fetch('/api/v1/auth/refresh', { method: 'POST', headers: { 'X-Requested-With': 'pfa-web' } });
    const { access_token } = (await r.json()) as { access_token: string };
    const res = await fetch(`/api/v1/households/${householdId}/dashboard`, { headers: { Authorization: `Bearer ${access_token}` } });
    return (await res.json()) as Dash;
  }, householdId);
}

test.describe('reporting', () => {
  test('E2E-02 + US-018: quick entry → overview week card updates; pace verdict, week change, categories, over budget', async ({ page }, info) => {
    await register(page, newUser(info, 'ringkas'));
    const householdId = await createHousehold(page, 'Keluarga Ani');
    const week = page.getByRole('region', { name: /^Minggu ini/ });
    const pace = page.getByRole('region', { name: /^Laju pengeluaran/ });

    // AC-018-2 (owner): no budget yet → spending only and the CTA (MT-RP-02).
    await expect(week.getByText('Belum ada target karena anggaran bulan ini belum diatur.')).toBeVisible();
    await expect(pace.getByText('Atur anggaran supaya terlihat apakah pengeluaran sesuai rencana.')).toBeVisible();
    await pace.getByRole('link', { name: 'Atur anggaran bulan ini' }).click();
    await expect(page.getByRole('heading', { name: 'Anggaran', level: 1 })).toBeVisible();
    await page.getByRole('button', { name: 'Atur anggaran' }).click();
    await page.getByLabel('Anggaran bulan ini').fill('2jt');
    await page.getByRole('button', { name: 'Simpan' }).click();
    await expect(page.getByText('Anggaran disimpan.')).toBeVisible();
    await page.getByRole('navigation', { name: 'Navigasi rumah tangga' }).getByRole('link', { name: 'Ringkasan', exact: true }).click();

    let d = await dashboard(page, householdId);
    const target = d.current_week.target_amount;
    expect(target, 'the current week has a target once the budget is set').not.toBeNull();
    await expect(page.getByRole('heading', { name: 'Belum ada transaksi' })).toBeVisible();
    await expect(week.getByLabel('Sisa target')).toHaveText(rp(target!)); // MT-RP-01
    await expect(week.getByText('Sesuai rencana')).toBeVisible();

    // E2E-02 / AC-009-2: quick entry over the overview; the week card updates without a reload.
    const sheet = await openEntry(page);
    await sheet.getByLabel('Nama barang').fill('Teh');
    await sheet.getByLabel('Harga').fill('10k');
    await choose(page, sheet.getByLabel('Kategori'), 'Makan & Minum');
    await sheet.getByRole('button', { name: 'Simpan' }).click();
    await expect(page.getByText('Tersimpan · Rp10.000')).toBeVisible();
    await expect(week.getByLabel('Sisa target')).toHaveText(rp(target! - 10_000));
    await expect(week.getByText('Realisasi')).toBeVisible();
    await expect(week).toContainText('Rp10.000');
    const recent = page.getByRole('region', { name: 'Transaksi terakhir' });
    await expect(recent.getByRole('link', { name: /Teh/ })).toContainText('Makan & Minum');

    // AC-018-4: spending puts the month exactly Rp178.333 above the even pace (MT-RP-03).
    await seedTransactions(page, householdId, [{ category: 'Belanja Dapur', date: jakartaDate(-7), name: 'Beras', amount: 50_000 }]);
    d = await dashboard(page, householdId);
    const extra = d.pace.planned_to_date! + 178_333 - d.pace.actual_to_date;
    await seedTransactions(page, householdId, [{ category: 'Transportasi', date: jakartaDate(), name: 'Servis motor', amount: extra }]);
    await page.reload();
    await expect(pace.getByLabel('Laju dibanding rencana')).toHaveText(/Rp178\.333 di atas rencana/);
    await expect(pace).toContainText(/% anggaran terpakai per hari ini, padahal bulan baru berjalan \d+% \(\d+ dari \d+ hari\)\./);

    // AC-009-4: over the week's target is shown, never blocked (MT-RP-04).
    d = await dashboard(page, householdId);
    expect(d.current_week.over_target).toBe(true);
    await expect(week.getByText('Di atas target')).toBeVisible();
    await expect(week.getByLabel('Melebihi target')).toHaveText(rp(Math.abs(d.current_week.difference!)));

    // AC-018-1: week over week and categories, largest first (MT-RP-05, MT-RP-06).
    const change = page.getByRole('region', { name: 'Dibanding minggu lalu' });
    if (d.week_change.percent === null) await expect(change).toContainText('— (minggu lalu kosong)');
    else await expect(change.getByLabel('Perubahan dibanding minggu lalu')).toContainText(rp(Math.abs(d.week_change.amount)));
    const cats = page.getByRole('region', { name: 'Kategori bulan ini' }).getByRole('listitem');
    await expect(cats.first()).toContainText('Transportasi');
    await expect(recent.getByRole('listitem')).toHaveCount(3);
    await expect(recent.getByRole('listitem').first()).toContainText(/Servis motor|Teh/);

    // AC-018-3: above the budget → negative remaining, "Melebihi anggaran" (MT-RP-07).
    d = await dashboard(page, householdId);
    await seedTransactions(page, householdId, [{ category: 'Belanja', date: jakartaDate(), name: 'Kulkas', amount: d.month.budget_amount! - d.month.actual_amount + 78_333 }]);
    await page.reload();
    await expect(pace.getByText('Melebihi anggaran')).toBeVisible();
    await expect(pace).toContainText('−Rp78.333');
    await expect(recent.getByRole('listitem')).toHaveCount(4);
  });

  test('US-019: weekly report — target, actual, difference, status per week; change −Rp50.000 (−10,0%); "—" after an empty week', async ({ page }, info) => {
    await register(page, newUser(info, 'mingguan'));
    const householdId = await createHousehold(page, 'Keluarga Ani');
    await page.getByRole('navigation', { name: 'Navigasi rumah tangga' }).getByRole('link', { name: 'Anggaran' }).click();
    await page.getByRole('button', { name: 'Atur anggaran' }).click();
    await page.getByLabel('Anggaran bulan ini').fill('2jt');
    await page.getByRole('button', { name: 'Simpan' }).click();
    await expect(page.getByText('Anggaran disimpan.')).toBeVisible();
    // Last week 500.000, this week 450.000; two weeks ago nothing (AC-019-2, AC-019-3).
    await seedTransactions(page, householdId, [
      { category: 'Belanja Dapur', date: jakartaDate(-7), name: 'Beras', amount: 500_000 },
      { category: 'Makan & Minum', date: jakartaDate(), name: 'Bakso', amount: 450_000 },
    ]);

    await page.getByRole('navigation', { name: 'Navigasi rumah tangga' }).getByRole('link', { name: 'Laporan' }).click(); // MT-RP-11
    await expect(page).toHaveURL(`/h/${householdId}/reports/weekly`);
    await expect(page.getByRole('heading', { name: 'Laporan mingguan', level: 1 })).toBeVisible();
    await expect(page.getByRole('region', { name: 'Realisasi vs target, 8 minggu terakhir' }).getByRole('img')).toBeVisible();
    const table = page.getByRole('region', { name: 'Tabel mingguan' });
    const rows = table.locator('tbody tr');
    await expect(rows).toHaveCount(8);

    // AC-019-1: the newest row is this week, with the server's target and the difference.
    const dash = await page.evaluate(async (householdId) => {
      const r = await fetch('/api/v1/auth/refresh', { method: 'POST', headers: { 'X-Requested-With': 'pfa-web' } });
      const { access_token } = (await r.json()) as { access_token: string };
      const res = await fetch(`/api/v1/households/${householdId}/dashboard`, { headers: { Authorization: `Bearer ${access_token}` } });
      return (await res.json()) as { current_week: { target_amount: number } };
    }, householdId);
    const now = rows.first();
    const target = dash.current_week.target_amount;
    await expect(now).toContainText('Berjalan');
    await expect(now.locator('td').nth(1)).toHaveText(rp(target));
    await expect(now.locator('td').nth(2)).toHaveText('Rp450.000');
    await expect(now.locator('td').nth(3)).toHaveText(rp(target - 450_000));
    await expect(now.locator('td').nth(4)).toHaveText('−Rp50.000(−10,0%)'); // AC-019-3
    await expect(rows.nth(1)).toContainText('Selesai');
    await expect(rows.nth(1).locator('td').nth(2)).toHaveText('Rp500.000');
    await expect(rows.nth(1).locator('td').nth(4)).toHaveText('—'); // AC-019-2: the week before was empty
    await expect(table.getByLabel('Total realisasi')).toHaveText('Rp950.000');
  });

  test('US-020: monthly report — totals, categories sorted and adding up, top items, weeks; a deleted expense counts nowhere', async ({ page }, info) => {
    await register(page, newUser(info, 'bulanan'));
    const householdId = await createHousehold(page, 'Keluarga Ani');
    await page.getByRole('navigation', { name: 'Navigasi rumah tangga' }).getByRole('link', { name: 'Anggaran' }).click();
    await page.getByRole('button', { name: 'Atur anggaran' }).click();
    await page.getByLabel('Anggaran bulan ini').fill('1jt');
    await page.getByRole('button', { name: 'Simpan' }).click();
    await expect(page.getByText('Anggaran disimpan.')).toBeVisible();
    const today = jakartaDate();
    const [, , , , kulkas] = await seedTransactions(page, householdId, [
      { category: 'Belanja Dapur', date: today, name: 'Telur', amount: 28_000 },
      { category: 'Belanja Dapur', date: today, name: 'Beras', amount: 120_000 },
      { category: 'Makan & Minum', date: today, name: 'Bakso', amount: 25_000 },
      { category: 'Belanja Dapur', date: today, name: 'telur', amount: 30_000 },
      { category: 'Belanja', date: today, name: 'Kulkas', amount: 2_000_000 },
    ]);
    await page.evaluate(async ({ householdId, id }) => { // AC-020-2
      const r = await fetch('/api/v1/auth/refresh', { method: 'POST', headers: { 'X-Requested-With': 'pfa-web' } });
      const { access_token } = (await r.json()) as { access_token: string };
      await fetch(`/api/v1/households/${householdId}/transactions/${id}`, { method: 'DELETE', headers: { Authorization: `Bearer ${access_token}` } });
    }, { householdId, id: kulkas! });

    await page.getByRole('navigation', { name: 'Navigasi rumah tangga' }).getByRole('link', { name: 'Laporan' }).click(); // MT-RP-16
    await page.getByRole('navigation', { name: 'Jenis laporan' }).getByRole('link', { name: 'Bulanan' }).click();
    await expect(page).toHaveURL(`/h/${householdId}/reports/monthly/${today.slice(0, 7)}`);
    await expect(page.getByRole('heading', { name: 'Laporan bulanan', level: 1 })).toBeVisible();

    // AC-020-1: 203.000 spent of 1.000.000 → 797.000 left, 20,3% used.
    const summary = page.getByRole('region', { name: 'Ringkasan bulan' });
    await expect(summary.getByLabel('Pengeluaran')).toHaveText('Rp203.000');
    await expect(summary.getByLabel('Sisa anggaran')).toHaveText('Rp797.000');
    await expect(summary).toContainText('dari Rp1.000.000 · 20,3% terpakai');

    // AC-020-1, AC-020-3: categories largest first; their amounts add up to the month.
    const cats = page.getByRole('region', { name: 'Per kategori' }).getByRole('listitem');
    await expect(cats).toHaveCount(2);
    await expect(cats.nth(0)).toContainText('Belanja Dapur');
    await expect(cats.nth(0)).toContainText('Rp178.000 87,7%');
    await expect(cats.nth(1)).toContainText('Rp25.000 12,3%');

    // Top items: "Telur" and "telur" are one item bought twice; Kulkas (deleted) is absent.
    const items = page.getByRole('region', { name: 'Barang terbesar' }).locator('tbody tr');
    await expect(items).toHaveCount(3);
    await expect(items.nth(0)).toHaveText(/^Beras1×Rp120\.000$/);
    await expect(items.nth(1)).toHaveText(/^telur2×Rp58\.000$/);
    await expect(page.getByText('Kulkas')).toHaveCount(0);

    // SRS-PRC-004 (AC-037-6): "Telur" then "telur" this month → one change, first → last price.
    const prices = page.getByRole('region', { name: 'Harga berubah bulan ini' }).locator('tbody tr');
    await expect(prices).toHaveCount(1);
    await expect(prices.nth(0)).toContainText('telur');
    await expect(prices.nth(0)).toContainText('per pcs');
    await expect(prices.nth(0)).toContainText('Rp28.000 → Rp30.000');
    await expect(prices.nth(0)).toContainText('+Rp2.000');
    await expect(prices.nth(0).getByRole('img', { name: /^telur: Naik Rp2\.000 dari Rp28\.000/ })).toBeVisible();
    await expectAccessible(page, 'S-12 Laporan bulanan with price changes'); // M11.3

    // Weeks: one row per week of the month; this week "Berjalan" with the spending.
    const weeks = page.getByRole('region', { name: 'Per minggu' }).locator('tbody tr');
    expect(await weeks.count()).toBeGreaterThanOrEqual(4);
    const current = weeks.filter({ hasText: 'Berjalan' });
    await expect(current).toHaveCount(1);
    await expect(current.locator('td').nth(2)).toHaveText('Rp203.000');

    // Month navigation: last month has no budget.
    await page.getByRole('link', { name: 'Bulan sebelumnya' }).click();
    await expect(summary.getByText('Belum diatur')).toBeVisible();
    await expect(page.getByRole('region', { name: 'Harga berubah bulan ini' })).toContainText('Belum ada harga yang berubah bulan ini.');
    await expect(summary.getByLabel('Pengeluaran')).toHaveText('Rp0');
  });
});
