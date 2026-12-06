import type { Page } from '@playwright/test';
import { expectAccessible } from './support/a11y';
import { createHousehold } from './support/household';
import { newUser, register } from './support/identity';
import { jakartaDate, openEntry, openHistory } from './support/ledger';
import { expect, test } from './support/test';

// MVP 2 import journeys (delivery plan MVP 2 §M8.3; UX spec MVP 2 §3.3 S-19).

/** dd/mm/yyyy of a day relative to the E2E date. */
const dmy = (days: number) => jakartaDate(days).split('-').reverse().join('/');

function belanjaCSV(): Buffer {
  return Buffer.from(
    [
      'Tanggal;Nama barang;Jumlah;Satuan;Harga;Toko;Kategori',
      `${dmy(-2)};Beras;5;kg;15.000;Toko Ani;Belanja Dapur`,
      `${dmy(-2)};Telur;1,5;kg;;Toko Ani;Belanja Dapur`,
      `${dmy(-1)};Bakso;1;porsi;20.000;;Makan & Minum`,
      `${dmy(-1)};Es teh;2;gelas;5.000;;Makan & Minum`,
      `${dmy(-1)};Rokok;1;bks;30.000;;Belanja Dapur`,
    ].join('\n'),
  );
}

async function openImport(page: Page) {
  await openHistory(page);
  await page.getByRole('link', { name: 'Impor' }).click();
  await expect(page.getByRole('heading', { name: 'Impor', level: 1 })).toBeVisible();
}

async function uploadCSV(page: Page) {
  await page.getByLabel('Pilih file').setInputFiles({ name: 'belanja.csv', mimeType: 'text/csv', buffer: belanjaCSV() });
  await page.getByRole('button', { name: 'Lanjut' }).click();
  await expect(page.getByRole('combobox', { name: 'Isi kolom Nama barang' })).toHaveText('Nama barang');
}

const summary = (page: Page) => page.getByText(/baris → \d+ transaksi/);
const group = (page: Page, item: string) => page.getByRole('region').filter({ has: page.getByText(item, { exact: true }) });

test.describe('import', () => {
  test('E2E-12 (US-032..US-034): CSV → columns → fix, skip, join → save → re-import warning', async ({ page }, info) => {
    await register(page, newUser(info, 'import'));
    await createHousehold(page, 'Keluarga Ani');
    await openImport(page);
    await expectAccessible(page, 'S-19 Sumber'); // M11.3: every S-19 step

    // step 1 → 2: the header is recognized (BR-022) and the mapping proposed
    await uploadCSV(page);
    await expect(page.getByRole('combobox', { name: 'Isi kolom Harga' })).toHaveText('Harga satuan');
    await expect(page.getByRole('combobox', { name: 'Isi kolom Toko' })).toHaveText('Toko');
    await expectAccessible(page, 'S-19 Kolom');
    await page.getByRole('button', { name: 'Periksa' }).click();

    // step 3: BR-023 groups, newest first; Telur has no price (SRS-IMP-005)
    await expect(summary(page)).toHaveText('5 baris → 4 transaksi · 1 baris perlu dicek');
    await expect(page.getByRole('button', { name: 'Simpan semua' })).toBeDisabled();
    await expect(group(page, 'Beras')).toContainText('Toko Ani');
    await expectAccessible(page, 'S-19 Periksa');

    // fix, skip, join (SRS-IMP-006)
    await group(page, 'Telur').getByLabel('Perbaiki Harga satuan').fill('28.000');
    await group(page, 'Telur').getByRole('button', { name: 'Terapkan' }).click();
    await expect(summary(page)).toHaveText('5 baris → 4 transaksi');
    await expect(group(page, 'Telur')).toContainText('Rp117.000');
    await group(page, 'Rokok').getByRole('button', { name: 'Lewati' }).click();
    await expect(summary(page)).toHaveText('4 baris → 3 transaksi · 1 dilewati');
    await group(page, 'Es teh').getByRole('button', { name: 'Gabung dengan atas' }).click();
    await expect(summary(page)).toHaveText('4 baris → 2 transaksi · 1 dilewati');
    await expect(group(page, 'Es teh')).toContainText('Bakso');
    await expect(group(page, 'Es teh')).toContainText('Rp30.000');

    // save all (SRS-IMP-007) → Transaksi filtered to the imported dates
    await page.getByRole('button', { name: 'Simpan semua' }).click();
    await expect(page.getByText('2 transaksi diimpor')).toBeVisible();
    await expect(page.getByRole('heading', { name: 'Transaksi', level: 1 })).toBeVisible();
    await expect(page.getByRole('combobox', { name: 'Periode' })).toHaveText('Pilih tanggal…');
    await expect(page.getByRole('link', { name: /Toko Ani/ })).toBeVisible();
    await expect(page.getByRole('link', { name: /Bakso/ })).toBeVisible();
    await expect(page.getByLabel('Total periode')).toContainText('Rp147.000');

    // the same file again: duplicate warning, the user may continue (SRS-IMP-008)
    await page.getByRole('link', { name: 'Impor' }).click();
    await uploadCSV(page);
    await page.getByRole('button', { name: 'Periksa' }).click();
    await expect(page.getByText(/Data ini sudah diimpor .* \(4 baris\)\. Lanjutkan hanya kalau memang belum tercatat\./)).toBeVisible();
  });

  test('E2E-12 (US-033, BR-030): pasted range; a WhatsApp export from S-06 opens in Impor', async ({ page }, info) => {
    await register(page, newUser(info, 'paste'));
    const householdId = await createHousehold(page, 'Keluarga Ani');

    // S-06 hands a multi-message export to S-19 with its text (BR-030 rule 3)
    const sheet = await openEntry(page);
    await sheet.getByRole('button', { name: 'Tulis atau tempel' }).click();
    const [y, m, d] = jakartaDate(-1).split('-');
    const stamp = `${d}/${m}/${y!.slice(2)}`;
    await sheet.getByLabel('Tulis atau tempel pengeluaran').fill(`[${stamp}, 08.00.00] Ibu: kangkung 10k\n[${stamp}, 09.00.00] Ibu: jeruk 3k\ntomat 1k`);
    await sheet.getByRole('button', { name: 'Baca' }).click();
    await expect(sheet.getByText('Ini ekspor chat dengan 2 pesan.')).toBeVisible();
    await sheet.getByRole('link', { name: 'Buka di Impor' }).click();
    await expect(page).toHaveURL(`/h/${householdId}/transactions/import`);
    await expect(page.getByLabel('Atau tempel dari spreadsheet')).toHaveValue(/kangkung 10k/);
    await page.getByRole('button', { name: 'Lanjut' }).click();

    // one transaction per message; a new member has no category to guess (BR-019 rule 4)
    await expect(summary(page)).toHaveText('2 baris → 2 transaksi · 2 baris perlu dicek');
    // picking a category fixes the group, and its picker goes away
    await group(page, 'kangkung').getByRole('combobox', { name: 'Kategori' }).click();
    await page.getByRole('option', { name: 'Belanja Dapur', exact: true }).click();
    await expect(summary(page)).toHaveText('2 baris → 2 transaksi · 1 baris perlu dicek');
    await expect(group(page, 'kangkung')).toContainText('Belanja Dapur');
    await group(page, 'jeruk').getByRole('combobox', { name: 'Kategori' }).click();
    await page.getByRole('option', { name: 'Belanja Dapur', exact: true }).click();
    await expect(summary(page)).toHaveText('2 baris → 2 transaksi');
    await page.getByRole('button', { name: 'Simpan semua' }).click();
    await expect(page.getByText('2 transaksi diimpor')).toBeVisible();
    await expect(page.getByLabel('Total periode')).toContainText('Rp14.000');

    // a range pasted from a spreadsheet (tab-separated, SRS-IMP-001)
    await page.getByRole('link', { name: 'Impor' }).click();
    await page.getByLabel('Atau tempel dari spreadsheet').fill('Nama\tJumlah\tHarga\tKategori\nTelur\t1,5\t28000\tBelanja Dapur\nTeh\t2\t5000\tMakan & Minum\n');
    await page.getByRole('button', { name: 'Lanjut' }).click();
    await page.getByRole('button', { name: 'Periksa' }).click();
    await expect(summary(page)).toHaveText('2 baris → 2 transaksi');
    await page.getByRole('button', { name: 'Simpan semua' }).click();
    await expect(page.getByText('2 transaksi diimpor')).toBeVisible();
    await expect(page.getByLabel('Total periode')).toContainText('Rp52.000');
  });
});
