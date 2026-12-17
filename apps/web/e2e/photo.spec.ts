import { createHousehold } from './support/household';
import { newUser, register } from './support/identity';
import { jakartaDate, openEntry, seedTransactions } from './support/ledger';
import { expect, test } from './support/test';

// MVP 3 photo entry (delivery plan MVP 3 §M17.1, UX spec MVP 3 §3.3, ADR-0035). The API
// runs with OCR_FAKE=true: the fake OCR answers by the picked file's name from
// services/api/.../adapters/ocr/fakeocr/fixtures, so any small image works here.

/** A valid 1×1 PNG: the browser must decode it to shrink it (SRS-PHO-005). */
const png = Buffer.from('iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mP8/x8AAwMCAO+ip1sAAAAASUVORK5CYII=', 'base64');

test.describe('photo entry', () => {
  test('E2E-23 (US-050): QRIS proof + caption "bensin" → form filled → saved; nothing read → text mode', async ({ page }, info) => {
    await register(page, newUser(info, 'photo'));
    const householdId = await createHousehold(page, 'Keluarga Ani');
    await seedTransactions(page, householdId, [{ category: 'Transportasi', date: jakartaDate(-10), name: 'bensin', amount: 50_000 }]);
    await page.reload();

    const sheet = await openEntry(page);
    await sheet.getByRole('button', { name: 'Foto', exact: true }).click();
    await expect(sheet.getByText('Foto tidak disimpan.')).toBeVisible();
    await sheet.getByRole('button', { name: 'Baca foto' }).click();
    await expect(sheet.getByText('Pilih fotonya dulu.')).toBeVisible();

    // AC-050-1: amount from the photo, name from the caption, category from history
    await sheet.getByLabel('Pilih foto').setInputFiles({ name: 'qris-bensin.png', mimeType: 'image/png', buffer: png });
    await expect(sheet.getByRole('img', { name: 'Foto yang dipilih' })).toBeVisible();
    await sheet.getByLabel('Keterangan (opsional)').fill('bensin');
    await sheet.getByRole('button', { name: 'Baca foto' }).click();

    await expect(sheet.getByText('Dibaca dari foto. Periksa lalu simpan.')).toBeVisible();
    await expect(sheet.getByLabel('Nama barang').first()).toHaveValue('bensin');
    await expect(sheet.getByLabel('Kategori')).toHaveText('Transportasi');
    await expect(sheet.getByRole('status').filter({ hasText: 'Total' }).or(sheet.getByLabel('Total'))).toContainText('Rp100.000');
    await sheet.getByRole('button', { name: 'Lihat teks' }).click();
    await expect(sheet.getByLabel('Tulis atau tempel pengeluaran')).toHaveValue(/^bensin 100000/);
    await sheet.getByRole('button', { name: 'Formulir' }).click();
    await sheet.getByRole('button', { name: 'Simpan' }).click();
    await expect(page.getByText('Tersimpan · Rp100.000')).toBeVisible();
    await expect(sheet).toBeHidden();

    // AC-050-4: nothing read → "Tulis sendiri" opens the text mode with caption and OCR text
    const again = await openEntry(page);
    await again.getByRole('button', { name: 'Foto', exact: true }).click();
    await again.getByLabel('Pilih foto').setInputFiles({ name: 'no-amount.png', mimeType: 'image/png', buffer: png });
    await again.getByLabel('Keterangan (opsional)').fill('parkir');
    await again.getByRole('button', { name: 'Baca foto' }).click();
    await expect(again.getByText('Tidak ada nominal yang terbaca dari foto.')).toBeVisible();
    await again.getByRole('button', { name: 'Tulis sendiri' }).click();
    await expect(again.getByLabel('Tulis atau tempel pengeluaran')).toHaveValue('parkir\nSELAMAT PAGI\nfoto pemandangan');

    // an unsupported file is refused in the browser
    await again.getByRole('button', { name: 'Foto', exact: true }).click();
    await again.getByLabel('Pilih foto').setInputFiles({ name: 'catatan.txt', mimeType: 'text/plain', buffer: Buffer.from('teh 5k') });
    await again.getByRole('button', { name: 'Baca foto' }).click();
    await expect(again.getByText('Foto tidak bisa dibaca. Pakai JPG, PNG atau WebP.')).toBeVisible();
  });
});
