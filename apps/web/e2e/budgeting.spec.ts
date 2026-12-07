import { createHousehold } from './support/household';
import { newUser, register } from './support/identity';
import { jakartaDate, seedTransactions } from './support/ledger';
import { expect, test } from './support/test';
import type { Locator } from '@playwright/test';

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

test.describe('budgeting', () => {
  test('E2E-05: owner sets budget → targets visible; changes budget → revision listed; next month suggests the last amount', async ({ page }, info) => {
    await register(page, newUser(info, 'budget'));
    await createHousehold(page, 'Keluarga Ani');
    await page.getByRole('navigation', { name: 'Navigasi rumah tangga' }).getByRole('link', { name: 'Anggaran' }).click(); // MT-BG-01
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
    await page.getByRole('navigation', { name: 'Navigasi rumah tangga' }).getByRole('link', { name: 'Anggaran' }).click();
    await page.getByRole('button', { name: 'Atur anggaran' }).click();
    await page.getByLabel('Anggaran bulan ini').fill('2jt');
    await page.getByRole('button', { name: 'Simpan' }).click();
    await expect(weeks.getByText('Berjalan', { exact: true })).toHaveCount(1); // MT-BG-02
  });

  test('AC-011-4: raising a backdated expense lowers only the later weeks; closed and current targets stay', async ({ page }, info) => {
    await register(page, newUser(info, 'koreksi'));
    const householdId = await createHousehold(page, 'Keluarga Ani');
    await page.getByRole('navigation', { name: 'Navigasi rumah tangga' }).getByRole('link', { name: 'Anggaran' }).click();
    await page.getByRole('button', { name: 'Atur anggaran' }).click();
    await page.getByLabel('Anggaran bulan ini').fill('10jt');
    await page.getByRole('button', { name: 'Simpan' }).click();
    await expect(page.getByText('Anggaran disimpan.')).toBeVisible();
    const weeks = page.getByRole('region', { name: 'Target per minggu' });

    // The E2E date (e2e/support/clock.ts) is mid-month: earlier (closed) and later weeks exist.
    const statuses = (await weekRows(weeks)).map((w) => w.status);
    expect(statuses, 'E2E_TEST_CLOCK must fall in a middle week of its month').toContain('Selesai');
    expect(statuses, 'E2E_TEST_CLOCK must fall in a middle week of its month').toContain('Akan datang');

    // An expense dated on the 1st (a closed week) exists; then its amount is raised.
    const [id] = await seedTransactions(page, householdId, [{ category: 'Makan & Minum', date: `${jakartaDate().slice(0, 7)}-01`, name: 'Beras', amount: 100_000 }]);
    await page.reload();
    const before = await weekRows(weeks);
    await page.goto(`/h/${householdId}/transactions/${id}`);
    await page.getByRole('button', { name: 'Ubah' }).click(); // MT-BG-11, AC-011-4
    const sheet = page.getByRole('dialog', { name: 'Ubah transaksi' });
    await sheet.getByLabel('Harga').fill('200k');
    await sheet.getByRole('button', { name: 'Simpan perubahan' }).click();
    await expect(page.getByText('Perubahan disimpan.')).toBeVisible();

    await page.getByRole('navigation', { name: 'Navigasi rumah tangga' }).getByRole('link', { name: 'Anggaran' }).click();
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

  test('E2E-17 (US-040): owner sets start day 25 → transition period announced → budget set for it → Anggaran shows its weeks', async ({ page }, info) => {
    // Every date follows the E2E clock: the household starts on day 1, so the current
    // period is the calendar month and the change makes the 1st–24th of next month a
    // transition period (BR-033, TV-016 kind).
    const today = jakartaDate();
    const [y, m] = today.split('-').map(Number) as [number, number];
    const utc = (yy: number, mm: number, dd: number) => new Date(Date.UTC(yy, mm - 1, dd));
    const short = new Intl.DateTimeFormat('id-ID', { month: 'short', timeZone: 'UTC' });
    const full = new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' });
    const next = utc(y, m + 1, 1);
    const ny = next.getUTCFullYear();
    const transition = `1–24 ${short.format(next)} ${ny}`;
    const after = utc(ny, next.getUTCMonth() + 2, 24);
    const nextRange = `25 ${short.format(next)}${after.getUTCFullYear() !== ny ? ` ${ny}` : ''} – 24 ${short.format(after)} ${after.getUTCFullYear()}`;

    await register(page, newUser(info, 'period'));
    await createHousehold(page, 'Keluarga Ani');
    const nav = page.getByRole('navigation', { name: 'Navigasi rumah tangga' });
    await nav.getByRole('link', { name: 'Anggaran' }).click(); // the current period (start day 1: this month)
    await page.getByRole('button', { name: 'Atur anggaran' }).click();
    await page.getByLabel('Anggaran bulan ini').fill('3jt');
    await page.getByRole('button', { name: 'Simpan' }).click();
    await expect(page.getByText('Anggaran disimpan.')).toBeVisible();

    // S-22 on Rumah tangga (AC-040-1).
    await nav.getByRole('link', { name: 'Pengaturan' }).click();
    await page.getByRole('link', { name: 'Rumah tangga' }).click();
    const section = page.getByRole('region', { name: 'Periode anggaran' });
    await expect(section.getByText(/^Periode berjalan: /)).toBeVisible();
    await section.getByRole('combobox', { name: 'Mulai tiap tanggal' }).click();
    await page.getByRole('option', { name: '25', exact: true }).click();
    await section.getByRole('button', { name: 'Simpan' }).click();
    await expect(section.getByText('Perubahan periode dijadwalkan.')).toBeVisible();
    const notice = section.getByRole('status').filter({ hasText: 'Berlaku setelah' });
    await expect(notice).toContainText(`Berlaku setelah ${full.format(utc(y, m + 1, 0))}.`);
    await expect(notice).toContainText(`Periode transisi ${transition} (24 hari). Lalu tiap tanggal 25.`);
    await expect(notice).toContainText('Saran anggaran periode transisi Rp2.400.000.'); // 3.000.000 × 24 ÷ 30

    // The transition period has its own budget and weeks (AC-040-2).
    await section.getByRole('link', { name: 'Atur anggaran periode transisi' }).click();
    await expect(page.getByRole('heading', { name: `Belum ada anggaran untuk ${transition}` })).toBeVisible();
    await expect(page.getByText('Periode transisi · 24 hari')).toBeVisible();
    await page.getByRole('button', { name: 'Atur anggaran (usul: Rp2.400.000)' }).click();
    await expect(page.getByLabel('Anggaran bulan ini')).toHaveValue('2400000');
    await page.getByRole('button', { name: 'Simpan' }).click();
    await expect(page.getByText('Anggaran disimpan.')).toBeVisible();
    await expect(page.getByRole('heading', { name: 'Anggaran periode' })).toBeVisible();
    const weeks = page.getByRole('region', { name: 'Target per minggu' });
    await expect(weeks.getByLabel('Total target')).toHaveText('Rp2.400.000');
    const rows = await weekRows(weeks);
    expect(rows.length).toBeGreaterThanOrEqual(4);
    for (const r of rows) expect(r.status).toBe('Akan datang');

    // Then regular periods from the 25th, labelled by range (BR-032 rule 2).
    await page.getByRole('link', { name: 'Periode berikutnya' }).click();
    await expect(page.getByRole('heading', { name: `Belum ada anggaran untuk ${nextRange}` })).toBeVisible();
    await page.getByRole('link', { name: 'Periode sebelumnya' }).click();
    await expect(page.getByLabel('Jumlah anggaran')).toHaveText('Rp2.400.000');
  });
});
