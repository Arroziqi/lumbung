import { createHousehold } from './support/household';
import { choose, newUser, register } from './support/identity';
import { jakartaDate, openEntry, openHistory, seedTransactions, type SeedTx } from './support/ledger';
import { expect, test } from './support/test';

// History, detail, edit and delete (US-011..US-013, E2E-04 list part; MT-LG-2x).

test.describe('ledger history', () => {
  test('US-013: history — 20 newest grouped by day with totals, load more, filter, search, custom range', async ({ page }, info) => {
    await register(page, newUser(info, 'hist'));
    const householdId = await createHousehold(page, 'Keluarga Ani');
    // 22 transactions, one per day from 2025-10-20 to 2025-11-10; two on 2025-11-10.
    const txs: SeedTx[] = Array.from({ length: 21 }, (_, n) => {
      const d = new Date(Date.UTC(2025, 9, 20 + n)).toISOString().slice(0, 10);
      return { category: n % 2 ? 'Belanja Dapur' : 'Makan & Minum', date: d, name: n === 5 ? 'Minyak goreng' : 'Teh', amount: 1000 * (n + 1) };
    });
    txs.push({ category: 'Makan & Minum', date: '2025-11-09', name: 'Kopi', amount: 500 });
    await seedTransactions(page, householdId, txs);

    await openHistory(page); // MT-LG-20, AC-013-1
    const list = page.getByRole('region', { name: 'Daftar transaksi' });
    await expect(list.getByRole('link')).toHaveCount(20);
    await expect(page.getByLabel('Total periode')).toContainText('22 transaksi');
    await expect(page.getByLabel('Total periode')).toContainText('Rp231.500'); // 1000 × (1+…+21) + 500
    await expect(list.getByRole('heading', { name: /November 2025/ })).toContainText('transaksi');
    await expect(list.getByRole('heading', { name: 'Minggu, 9 Nov 2025 Rp21.500' })).toBeVisible(); // day total: 21.000 + 500
    await list.getByRole('button', { name: 'Muat lagi' }).click();
    await expect(list.getByRole('link')).toHaveCount(22);
    await expect(list.getByRole('button', { name: 'Muat lagi' })).toHaveCount(0);

    await choose(page, page.getByLabel('Kategori'), 'Belanja Dapur'); // MT-LG-21, AC-013-2
    await expect(page.getByLabel('Total periode')).toContainText('10 transaksi');
    await expect(list.getByRole('link').first()).toContainText('Belanja Dapur');
    await choose(page, page.getByLabel('Kategori'), 'Semua kategori');

    await page.getByLabel('Cari transaksi').fill('MINYAK'); // MT-LG-22, AC-013-3
    await expect(list.getByRole('link')).toHaveCount(1);
    await expect(list.getByRole('link')).toContainText('Minyak goreng');
    await page.getByLabel('Cari transaksi').fill('tidak ada');
    await expect(page.getByRole('heading', { name: 'Tidak ada yang cocok' })).toBeVisible();
    await page.getByRole('button', { name: 'Hapus filter' }).click();

    await choose(page, page.getByLabel('Periode', { exact: true }), 'Pilih tanggal…'); // MT-LG-23, AC-013-4
    await page.getByLabel('Dari tanggal').fill('2025-10-28');
    await page.getByLabel('Sampai tanggal').fill('2025-11-03');
    await expect(page.getByLabel('Total periode')).toContainText('7 transaksi · 28 Okt 2025 – 3 Nov 2025');
    await expect(page.getByLabel('Total periode')).toContainText('Rp84.000'); // days 9..15 → 1000 × (9+…+15)
    await expect(list.getByRole('heading', { level: 2 })).toHaveText([/November 2025/, /Oktober 2025/]);
  });

  test('US-011 + US-012 (E2E-04): edit a price → total recalculated, overview and monthly report too; stale edit refused; delete → gone everywhere; undo after save', async ({ page }, info) => {
    await register(page, newUser(info, 'edit'));
    const householdId = await createHousehold(page, 'Keluarga Ani');
    const [id] = await seedTransactions(page, householdId, [{ category: 'Makan & Minum', date: jakartaDate(-1), name: 'Teh', amount: 10000 }]);

    await openHistory(page);
    await page.getByRole('link', { name: /Teh/ }).click(); // MT-LG-24, S-09
    await expect(page).toHaveURL(`/h/${householdId}/transactions/${id}`);
    await expect(page.getByLabel('Total', { exact: true })).toHaveText('Rp10.000');

    await page.getByRole('button', { name: 'Ubah' }).click(); // AC-011-1
    const sheet = page.getByRole('dialog', { name: 'Ubah transaksi' });
    await expect(sheet.getByLabel('Nama barang')).toHaveValue('Teh');
    await sheet.getByLabel('Harga').fill('12k');
    await sheet.getByRole('button', { name: 'Simpan perubahan' }).click();
    await expect(page.getByText('Perubahan disimpan.')).toBeVisible();
    await expect(page.getByLabel('Total', { exact: true })).toHaveText('Rp12.000');
    // E2E-04 overview part: the dashboard shows the edited amount (MT-RP-08).
    await page.getByRole('navigation', { name: 'Navigasi rumah tangga' }).getByRole('link', { name: 'Ringkasan', exact: true }).click();
    await expect(page.getByRole('region', { name: 'Transaksi terakhir' }).getByRole('link', { name: /Teh/ })).toContainText('Rp12.000');
    // E2E-04 reports part: the monthly report of that month counts the new amount (MT-RP-20).
    const reportURL = `/h/${householdId}/reports/monthly/${jakartaDate(-1).slice(0, 7)}`;
    await page.goto(reportURL);
    await expect(page.getByRole('region', { name: 'Ringkasan bulan' }).getByLabel('Pengeluaran')).toHaveText('Rp12.000');
    await page.goto(`/h/${householdId}/transactions/${id}`);
    await expect(page.getByLabel('Total', { exact: true })).toHaveText('Rp12.000'); // loaded at version 2 before the other device saves

    // AC-011-2: someone else saves first (version 2 → 3), then this page saves version 2.
    await page.evaluate(async ({ householdId, id }) => {
      const r = await fetch('/api/v1/auth/refresh', { method: 'POST', headers: { 'X-Requested-With': 'pfa-web' } });
      const { access_token } = (await r.json()) as { access_token: string };
      await fetch(`/api/v1/households/${householdId}/transactions/${id}`, {
        method: 'PATCH', headers: { Authorization: `Bearer ${access_token}`, 'Content-Type': 'application/json' },
        body: JSON.stringify({ version: 2, notes: 'diubah di perangkat lain' }),
      });
    }, { householdId, id });
    await page.getByRole('button', { name: 'Ubah' }).click();
    await page.getByRole('dialog', { name: 'Ubah transaksi' }).getByLabel('Harga').fill('15k');
    await page.getByRole('dialog', { name: 'Ubah transaksi' }).getByRole('button', { name: 'Simpan perubahan' }).click();
    await expect(page.getByText('Data sudah diubah, muat ulang. Perubahanmu belum disimpan.')).toBeVisible(); // MT-LG-25
    await expect(page.getByText('diubah di perangkat lain')).toBeVisible(); // reloaded
    await expect(page.getByLabel('Total', { exact: true })).toHaveText('Rp12.000');

    await page.getByRole('button', { name: 'Hapus' }).click(); // MT-LG-26, AC-012-1
    await page.getByRole('dialog', { name: 'Hapus transaksi ini?' }).getByRole('button', { name: 'Hapus' }).click();
    await expect(page).toHaveURL(`/h/${householdId}/transactions`);
    await expect(page.getByText('Transaksi dihapus.')).toBeVisible();
    await expect(page.getByRole('heading', { name: 'Belum ada transaksi' })).toBeVisible();
    await page.goto(`/h/${householdId}/transactions/${id}`);
    await expect(page.getByRole('heading', { name: 'Transaksi tidak ditemukan' })).toBeVisible();
    // E2E-04 overview part: a deleted transaction counts nowhere (SRS-RPT-006, MT-RP-08).
    await page.getByRole('navigation', { name: 'Navigasi rumah tangga' }).getByRole('link', { name: 'Ringkasan', exact: true }).click();
    await expect(page.getByRole('heading', { name: 'Belum ada transaksi' })).toBeVisible();
    await expect(page.getByRole('region', { name: /^Laju pengeluaran/ }).getByLabel('Terpakai bulan ini')).toHaveText('Rp0');
    await page.goto(reportURL);
    await expect(page.getByRole('region', { name: 'Ringkasan bulan' }).getByLabel('Pengeluaran')).toHaveText('Rp0');
    await expect(page.getByRole('region', { name: 'Barang terbesar' })).toContainText('Belum ada pengeluaran.');

    // Undo right after recording (UX spec §3.2): the new transaction is deleted again.
    await page.goto(`/h/${householdId}/transactions`);
    const entry = await openEntry(page); // MT-LG-27
    await entry.getByLabel('Nama barang').fill('Kopi');
    await entry.getByLabel('Harga').fill('8k');
    await entry.getByRole('button', { name: 'Simpan' }).click();
    await expect(page.getByText('Tersimpan · Rp8.000')).toBeVisible();
    await expect(page.getByRole('link', { name: /Kopi/ })).toBeVisible();
    await page.getByRole('button', { name: 'Batalkan' }).click();
    await expect(page.getByText('Dibatalkan. Transaksi dihapus.')).toBeVisible();
    await expect(page.getByRole('link', { name: /Kopi/ })).toHaveCount(0);
  });
});
