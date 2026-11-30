import { createHousehold } from './support/household';
import { newUser, register } from './support/identity';
import { expect, test } from './support/test';

// Budget journeys (testing strategy §6; manual test scenarios §4, MT-BG-*).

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
});
