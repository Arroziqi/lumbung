import { createHousehold } from './support/household';
import { newUser, register } from './support/identity';
import { expectDefaultCategories, openCategories } from './support/ledger';
import { expect, test } from './support/test';

// Ledger journeys (testing strategy §6; manual test scenarios §3, MT-LG-*).

test.describe('ledger', () => {
  test('US-014: owner manages categories — add, duplicate refused, rename, archive', async ({ page }, info) => {
    await register(page, newUser(info, 'cat'));
    await createHousehold(page, 'Keluarga Ani');
    await openCategories(page);
    await expectDefaultCategories(page);
    const active = page.getByRole('region', { name: /Kategori aktif/ });
    const archived = page.getByRole('region', { name: 'Diarsipkan' });

    await page.getByLabel('Kategori baru').fill('  Jajan   Anak '); // MT-LG-02, AC-014-1
    await page.getByRole('button', { name: 'Tambah' }).click();
    await expect(page.getByText('Kategori Jajan Anak ditambahkan.')).toBeVisible();
    await expect(active.getByRole('listitem').last()).toContainText('Jajan AnakBuatan sendiri');
    await expect(active.getByRole('heading')).toHaveText('Kategori aktif (10)');

    await page.getByLabel('Kategori baru').fill('hiburan'); // MT-LG-03, AC-014-2
    await page.getByRole('button', { name: 'Tambah' }).click();
    await expect(page.getByText('Nama kategori sudah dipakai kategori aktif.')).toBeVisible();

    await page.getByRole('button', { name: 'Ubah nama Jajan Anak' }).click(); // MT-LG-04, SRS-CAT-002
    await page.getByLabel('Nama baru untuk Jajan Anak').fill('Jajan Sekolah');
    await page.getByRole('button', { name: 'Simpan' }).click();
    await expect(page.getByText('Nama kategori diubah.')).toBeVisible();
    await expect(active).toContainText('Jajan Sekolah');

    await expect(archived).toContainText('Tidak ada.');
    await page.getByRole('button', { name: 'Arsipkan Hiburan' }).click(); // MT-LG-05, AC-014-3
    await expect(page.getByRole('dialog', { name: 'Arsipkan Hiburan?' })).toBeVisible();
    await page.getByRole('dialog').getByRole('button', { name: 'Arsipkan' }).click();
    await expect(page.getByText('Kategori Hiburan diarsipkan.')).toBeVisible();
    await expect(archived).toContainText('HiburanDiarsipkan · tetap tampil di transaksi lama');
    await expect(active).not.toContainText('Hiburan');
    await expect(archived.getByRole('button')).toHaveCount(0);

    await page.reload(); // persisted
    await expect(archived).toContainText('Hiburan');
    await expect(page.getByRole('region', { name: /Kategori aktif/ }).getByRole('heading')).toHaveText('Kategori aktif (9)');
  });
});
