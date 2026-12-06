import type { Page } from '@playwright/test';
import { createHousehold } from './support/household';
import { choose, newUser, register } from './support/identity';
import { jakartaDate, openCategories, openEntry, openHistory, seedTransactions } from './support/ledger';
import { expect, test } from './support/test';

// Income (MVP 3, testing strategy §6 E2E-16; US-038, SRS-INC-001..004).

interface Dash {
  month: { actual_amount: number };
  current_week: { actual_amount: number };
}

async function dashboard(page: Page, householdId: string): Promise<Dash> {
  return page.evaluate(async (householdId) => {
    const r = await fetch('/api/v1/auth/refresh', { method: 'POST', headers: { 'X-Requested-With': 'pfa-web' } });
    const { access_token } = (await r.json()) as { access_token: string };
    const res = await fetch(`/api/v1/households/${householdId}/dashboard`, { headers: { Authorization: `Bearer ${access_token}` } });
    return (await res.json()) as Dash;
  }, householdId);
}

test.describe('income', () => {
  test('E2E-16 (US-038): record income → "+" in Transaksi, not in the week actual; Jenis filter; detail', async ({ page }, info) => {
    await register(page, newUser(info, 'income'));
    const householdId = await createHousehold(page, 'Keluarga Ani');
    await seedTransactions(page, householdId, [{ category: 'Makan & Minum', date: jakartaDate(), name: 'Teh', amount: 10000 }]);
    const before = await dashboard(page, householdId);

    // S-14: income categories on their own tab (AC-038-4).
    await openCategories(page);
    await page.getByRole('button', { name: 'Pemasukan' }).click();
    await expect(page.getByRole('region', { name: /Kategori aktif/ })).toContainText('Gaji');
    await expect(page.getByRole('region', { name: /Kategori aktif/ })).not.toContainText('Makan & Minum');

    // S-06: Pengeluaran · Pemasukan switch (AC-038-1).
    await page.getByRole('navigation', { name: 'Navigasi rumah tangga' }).getByRole('link', { name: 'Ringkasan', exact: true }).click();
    const sheet = await openEntry(page);
    await sheet.getByRole('button', { name: 'Pemasukan' }).click();
    const income = page.getByRole('dialog', { name: 'Catat pemasukan' });
    await expect(income.getByText('Pemasukan tidak dihitung sebagai pengeluaran atau target mingguan.')).toBeVisible();
    await income.getByRole('button', { name: 'Simpan pemasukan' }).click();
    await expect(income.getByText('Wajib diisi.')).toBeVisible();
    await income.getByLabel('Jumlah').fill('5jt');
    await expect(income.getByText('= Rp5.000.000')).toBeVisible();
    await choose(page, income.getByLabel('Kategori pemasukan'), 'Gaji');
    await income.getByLabel('Catatan (opsional)').fill('Gaji Desember');
    const saved = page.waitForResponse((r) => r.url().endsWith(`/households/${householdId}/incomes`) && r.request().method() === 'POST');
    await income.getByRole('button', { name: 'Simpan pemasukan' }).click();
    expect((await saved).status()).toBe(201);
    expect(await (await saved).json()).toMatchObject({ type: 'income', total_amount: 5_000_000, items: [], category: { name: 'Gaji' }, description: 'Gaji Desember' });
    await expect(page.getByText('Pemasukan tersimpan · +Rp5.000.000')).toBeVisible();
    await expect(income).toBeHidden();

    // AC-038-2: spending and the week actual are unchanged (SRS-INC-004).
    const after = await dashboard(page, householdId);
    expect(after.current_week.actual_amount).toBe(before.current_week.actual_amount);
    expect(after.month.actual_amount).toBe(before.month.actual_amount);
    await expect(page.getByRole('region', { name: 'Transaksi terakhir' })).not.toContainText('Gaji Desember');

    // S-08: the income row with "+", both totals, and the Jenis filter.
    await openHistory(page);
    const list = page.getByRole('region', { name: 'Daftar transaksi' });
    await expect(list.getByRole('link')).toHaveCount(2);
    const row = list.getByRole('link', { name: /Gaji Desember/ });
    await expect(row).toContainText('+Rp5.000.000');
    await expect(row).toContainText('Pemasukan · Gaji');
    await expect(page.getByLabel('Total periode')).toContainText('Rp10.000');
    await expect(page.getByLabel('Total pemasukan')).toHaveText('+Rp5.000.000');
    await choose(page, page.getByLabel('Jenis'), 'Pemasukan');
    await expect(list.getByRole('link')).toHaveCount(1);
    await expect(list.getByRole('link')).toContainText('Gaji Desember');
    await choose(page, page.getByLabel('Jenis'), 'Pengeluaran');
    await expect(list.getByRole('link')).toHaveCount(1);
    await expect(list.getByRole('link')).toContainText('Teh');
    await choose(page, page.getByLabel('Jenis'), 'Semua');
    await expect(list.getByRole('link')).toHaveCount(2);

    // S-09: amount instead of items; edit the amount.
    await row.click();
    await expect(page.getByLabel('Jumlah pemasukan')).toHaveText('+Rp5.000.000');
    await page.getByRole('button', { name: 'Ubah' }).click();
    const edit = page.getByRole('dialog', { name: 'Ubah transaksi' });
    await expect(edit.getByLabel('Jumlah')).toHaveValue('5000000');
    await edit.getByLabel('Jumlah').fill('5,5jt');
    await edit.getByRole('button', { name: 'Simpan perubahan' }).click();
    await expect(page.getByText('Perubahan disimpan.')).toBeVisible();
    await expect(page.getByLabel('Jumlah pemasukan')).toHaveText('+Rp5.500.000');
  });

  test('E2E-16b (US-041): S-05 Pemasukan & sisa — empty state, Catat pemasukan, figures and rate', async ({ page }, info) => {
    await register(page, newUser(info, 'savings'));
    const householdId = await createHousehold(page, 'Keluarga Ani');
    await seedTransactions(page, householdId, [{ category: 'Makan & Minum', date: jakartaDate(), name: 'Belanja bulanan', amount: 1_950_000 }]);
    await page.goto(`/h/${householdId}/overview`);

    // AC-041-3: no income this period → sisa "—", no rate, "Catat pemasukan".
    const card = page.getByRole('region', { name: 'Pemasukan & sisa' });
    await expect(card).toContainText('Belum ada pemasukan periode ini.');
    await expect(card).toContainText('Sisa—');
    await expect(card).not.toContainText('Rasio sisa');

    // "Catat pemasukan" opens S-06 on Pemasukan.
    await card.getByRole('button', { name: 'Catat pemasukan' }).click();
    const income = page.getByRole('dialog', { name: 'Catat pemasukan' });
    await income.getByLabel('Jumlah').fill('7,5jt');
    await choose(page, income.getByLabel('Kategori pemasukan'), 'Gaji');
    await income.getByRole('button', { name: 'Simpan pemasukan' }).click();
    await expect(income).toBeHidden();

    // AC-041-1: income, spending, sisa and the rate with one decimal.
    await expect(card).toContainText('Pemasukan+Rp7.500.000');
    await expect(card).toContainText('PengeluaranRp1.950.000');
    await expect(card).toContainText('SisaRp5.550.000');
    await expect(card).toContainText('Rasio sisa74,0%');

    // "Lihat" opens Transaksi filtered to income.
    await card.getByRole('link', { name: 'Lihat' }).click();
    const list = page.getByRole('region', { name: 'Daftar transaksi' });
    await expect(list.getByRole('link')).toHaveCount(1);
    await expect(list.getByRole('link')).toContainText('+Rp7.500.000');
  });
});
