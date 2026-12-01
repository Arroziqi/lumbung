import { expect, type Page } from '@playwright/test';
import { formReady } from './identity';

// Steps shared by the household journeys (manual test scenarios §2, MT-HH-*).

const overviewURL = /\/h\/[0-9a-f-]{36}\/overview$/;

/** S-04 Onboarding → create household (US-003) → S-05 Ringkasan. Returns the household ID. */
export async function createHousehold(page: Page, name: string): Promise<string> {
  await formReady(page);
  await page.getByLabel('Nama rumah tangga').fill(name);
  await page.getByRole('button', { name: 'Buat rumah tangga' }).click();
  await expectOverview(page, name);
  const id = new URL(page.url()).pathname.split('/')[2];
  if (!id) throw new Error(`no household ID in ${page.url()}`);
  return id;
}

/** Signed in with a household: its overview with empty states (AC-003-1). */
export async function expectOverview(page: Page, householdName: string) {
  await expect(page).toHaveURL(overviewURL);
  await expect(page.getByRole('heading', { name: 'Ringkasan' })).toBeVisible();
  await expect(page.getByRole('banner').getByText(householdName)).toBeVisible();
  await expect(page.getByRole('heading', { name: 'Belum ada transaksi' })).toBeVisible();
}

/** S-15 Rumah tangga (US-008, AC-008-1): rename through Pengaturan. */
export async function renameHousehold(page: Page, from: string, to: string) {
  await page.getByRole('navigation', { name: 'Navigasi rumah tangga' }).getByRole('link', { name: 'Pengaturan' }).click();
  await page.getByRole('link', { name: 'Rumah tangga' }).click();
  await expect(page.getByRole('heading', { name: 'Rumah tangga', level: 1 })).toBeVisible();
  await formReady(page);
  const name = page.getByLabel('Nama rumah tangga');
  await expect(name).toHaveValue(from);
  await name.fill(to);
  await page.getByRole('button', { name: 'Simpan' }).click();
  await expect(page.getByText('Pengaturan disimpan.')).toBeVisible();
  await expect(page.getByRole('banner').getByText(to)).toBeVisible();
}
