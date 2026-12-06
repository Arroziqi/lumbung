import { createHousehold } from './support/household';
import { choose, newUser, register } from './support/identity';
import { jakartaDate, openEntry, openHistory, seedTransactions } from './support/ledger';
import { expect, test } from './support/test';

// MVP 2 text entry journeys (delivery plan MVP 2 §M7.3; UX spec MVP 2 §3.1, §3.5).

test.describe('capture', () => {
  test('E2E-10 (US-026, US-037): type text → draft with an issue → fix → save; price badge', async ({ page }, info) => {
    await register(page, newUser(info, 'text'));
    const householdId = await createHousehold(page, 'Keluarga Ani');
    await seedTransactions(page, householdId, [{ category: 'Belanja Dapur', date: jakartaDate(-6), name: 'Le Mineral', amount: 25_000 }]);
    await page.reload();

    const sheet = await openEntry(page);
    await sheet.getByRole('button', { name: 'Tulis atau tempel' }).click();
    await sheet.getByLabel('Tulis atau tempel pengeluaran').fill('Le Mineral 26k\nkangkung 10\nkopi 18k #b');
    await sheet.getByRole('button', { name: 'Baca' }).click();

    // the draft is the normal form, issues on their fields (UX spec MVP 2 §3.1)
    await expect(sheet.getByText('1 hal perlu dicek sebelum disimpan.')).toBeVisible();
    await expect(sheet.getByLabel('Nama barang').first()).toHaveValue('Le Mineral');
    await expect(sheet.getByText('dibaca Rp10.000')).toBeVisible(); // D2-13
    const prev = new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short', timeZone: 'UTC' }).format(new Date(`${jakartaDate(-6)}T00:00:00Z`));
    await expect(sheet.getByRole('img', { name: `Naik Rp1.000 dari Rp25.000 (${prev})` })).toBeVisible(); // BR-031
    await expect(sheet.getByText('Kategori “b” tidak ditemukan. Pilih:')).toBeVisible();
    await expect(sheet.getByRole('status').filter({ hasText: 'Total' }).or(sheet.getByLabel('Total'))).toContainText('Rp54.000');

    await sheet.getByRole('button', { name: 'Simpan' }).click(); // blocked while an issue remains (SRS-DRF-002)
    await expect(sheet.getByRole('alert')).toHaveText('Masih ada 1 hal yang perlu dicek.');
    await sheet.getByRole('button', { name: 'Belanja Dapur', exact: true }).click();
    await expect(sheet.getByLabel('Kategori')).toHaveText('Belanja Dapur');
    await sheet.getByRole('button', { name: 'Simpan' }).click();
    await expect(page.getByText('Tersimpan · Rp54.000')).toBeVisible();
    await expect(sheet).toBeHidden();

    // the transaction list shows the change of the saved row (BR-031 rule 4)
    await openHistory(page);
    await expect(page.getByRole('link', { name: /Le Mineral.*Naik Rp1\.000 dari Rp25\.000/ })).toBeVisible();
    await expect(page.getByText('↑1k')).toBeVisible();
  });

  test('E2E-11 (US-027): pasted receipt with a discount and a total mismatch', async ({ page }, info) => {
    await register(page, newUser(info, 'receipt'));
    await createHousehold(page, 'Keluarga Ani');
    const sheet = await openEntry(page);
    await sheet.getByRole('button', { name: 'Tulis atau tempel' }).click();
    await sheet.getByText('Format tabel Lumbung (untuk struk)').click();
    await expect(sheet.getByRole('button', { name: 'Salin prompt untuk AI' })).toBeVisible();
    await sheet.getByLabel('Tulis atau tempel pengeluaran').fill(
      'MINIMARKET A\nTEH PUCUK 2 3.500 7.000\nROTI 1 12.000 12.000\nDISKON -2.000\nTOTAL 19.000\nTUNAI 20.000\nKEMBALI 1.000',
    );
    await sheet.getByRole('button', { name: 'Baca' }).click();

    await expect(sheet.getByText('Struk Rp19.000 · tercatat Rp17.000 · selisih Rp2.000')).toBeVisible();
    await expect(sheet.getByText('diskon Rp2.000')).toBeVisible();
    await expect(sheet.getByLabel('Nama barang')).toHaveCount(2);
    await expect(sheet.getByLabel('Nama barang').nth(1)).toHaveValue('ROTI');
    // a new household has no history and no last category: the user picks one (BR-019 rule 4)
    await expect(sheet.getByText('Pilih kategori.')).toBeVisible();
    await choose(page, sheet.getByLabel('Kategori'), 'Belanja');
    await expect(sheet.getByText('Terbaca 2 item. Periksa lalu simpan.').or(sheet.getByText('Pilih kategori.'))).toBeVisible();
    await sheet.getByRole('button', { name: 'Simpan' }).click();
    await expect(page.getByText('Tersimpan · Rp17.000')).toBeVisible();
  });

  test('AC-026-9 (BR-021): the same expense again that day warns "Mungkin dobel" and still saves', async ({ page }, info) => {
    await register(page, newUser(info, 'dobel'));
    const householdId = await createHousehold(page, 'Keluarga Ani');
    const [teh] = await seedTransactions(page, householdId, [{ category: 'Makan & Minum', date: jakartaDate(), name: 'Teh', amount: 10_000 }]);
    await page.reload();

    const sheet = await openEntry(page);
    await sheet.getByRole('button', { name: 'Tulis atau tempel' }).click();
    await sheet.getByLabel('Tulis atau tempel pengeluaran').fill('teh 10k #makan');
    await sheet.getByRole('button', { name: 'Baca' }).click();
    await expect(sheet.getByText('Mungkin dobel dengan Teh Rp10.000 di tanggal yang sama.')).toBeVisible();
    await expect(sheet.getByRole('link', { name: 'Lihat' })).toHaveAttribute('href', `/h/${householdId}/transactions/${teh}`);
    await sheet.getByRole('button', { name: 'Simpan' }).click(); // a warning never blocks (BR-021)
    await expect(page.getByText('Tersimpan · Rp10.000')).toBeVisible();
  });
});
