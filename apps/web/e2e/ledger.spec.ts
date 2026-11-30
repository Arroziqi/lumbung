import { createHousehold } from './support/household';
import { newUser, register } from './support/identity';
import { expectDefaultCategories, jakartaDate, openCategories, openEntry, seedTransactions } from './support/ledger';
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

  test('US-009: quick entry over the current page — Teh, 10k, Makan & Minum, today', async ({ page }, info) => {
    await register(page, newUser(info, 'quick'));
    const householdId = await createHousehold(page, 'Keluarga Ani');
    const sheet = await openEntry(page); // MT-LG-10, AC-009-6: opens over the page
    await expect(page).toHaveURL(`/h/${householdId}/overview`);
    await expect(sheet.getByLabel('Nama barang')).toBeVisible();
    await expect(sheet.getByLabel('Jumlah', { exact: true })).toBeHidden(); // quantity/unit collapsed
    await expect(sheet.getByLabel('Keterangan')).toBeHidden();
    await expect(sheet.getByLabel('Kategori')).toHaveValue(/.+/);
    await expect(sheet.getByLabel('Tanggal')).toHaveValue(jakartaDate());

    await sheet.getByLabel('Nama barang').fill('Teh');
    await sheet.getByLabel('Harga').fill('10k'); // AC-009-1: the amount reads Rp10.000
    await expect(sheet.getByText('= Rp10.000')).toBeVisible();
    await expect(sheet.getByRole('status', { name: 'Total' })).toHaveText('Rp10.000');
    await sheet.getByLabel('Kategori').selectOption({ label: 'Makan & Minum' });

    await sheet.getByLabel('Tanggal').fill(jakartaDate(1)); // MT-LG-11, AC-009-3
    await sheet.getByRole('button', { name: 'Simpan' }).click();
    await expect(sheet.getByText('Tanggal tidak boleh di masa depan')).toBeVisible();

    await sheet.getByLabel('Tanggal').fill(jakartaDate());
    const saved = page.waitForResponse((r) => r.url().endsWith(`/households/${householdId}/transactions`) && r.request().method() === 'POST');
    await sheet.getByRole('button', { name: 'Simpan' }).click();
    const body = await (await saved).json();
    expect((await saved).status()).toBe(201);
    expect(body).toMatchObject({ total_amount: 10000, transaction_date: jakartaDate(), category: { name: 'Makan & Minum' }, can_modify: true });
    expect(body.items).toEqual([expect.objectContaining({ name: 'Teh', quantity: '1', unit: 'pcs', price_basis: 'total', subtotal: 10000 })]);
    await expect(page.getByText('Tersimpan · Rp10.000')).toBeVisible();
    await expect(sheet).toBeHidden();
    await expect(page).toHaveURL(`/h/${householdId}/overview`); // the page behind stays
  });

  test('E2E-03: entry form with 4 items via "Tambah item lain" (incl. line total 0.5 kg) → total Rp80.000, without leaving the page', async ({ page }, info) => {
    await register(page, newUser(info, 'receipt'));
    const householdId = await createHousehold(page, 'Keluarga Ani');
    await page.getByRole('banner').getByRole('link', { name: 'Pengaturan' }).click();
    await expect(page).toHaveURL(`/h/${householdId}/settings`);
    const sheet = await openEntry(page); // from another page (AC-009-6)

    const items = [
      { name: 'Ayam', price: '24.000', qty: '0,5', unit: 'kg', basis: 'Total' },
      { name: 'Telur', price: '28000', qty: '1', unit: 'kg', basis: 'Harga per satuan' },
      { name: 'Teh', price: '10rb' },
      { name: 'Minyak', price: '18k', qty: '1', unit: 'liter', basis: 'Harga per satuan' },
    ];
    for (const [i, it] of items.entries()) {
      if (i > 0) await sheet.getByRole('button', { name: '+ Tambah item lain' }).click(); // AC-010-6
      const block = sheet.getByRole('group', { name: `Item ${i + 1}` });
      await block.getByLabel('Nama barang').fill(it.name);
      await block.getByLabel(/^Harga/).fill(it.price);
      if (it.qty) {
        await block.getByText('Jumlah & satuan (opsional)').click();
        await block.getByLabel('Jumlah', { exact: true }).fill(it.qty);
        await block.getByLabel('Satuan').fill(it.unit as string);
        await block.getByRole('button', { name: it.basis as string, exact: true }).click();
      }
    }
    await sheet.getByLabel('Kategori').selectOption({ label: 'Belanja Dapur' });
    await expect(sheet.getByRole('status', { name: 'Total' })).toHaveText('Rp80.000'); // MT-LG-12, AC-010-1 (live)
    await expect(sheet.getByText('Total · 4 item')).toBeVisible();

    await sheet.getByRole('button', { name: '+ Tambah item lain' }).click(); // AC-010-2: remove before saving
    await sheet.getByRole('button', { name: 'Hapus item 5' }).click();
    await expect(sheet.getByText('Total · 4 item')).toBeVisible();

    const saved = page.waitForResponse((r) => r.url().endsWith(`/households/${householdId}/transactions`) && r.request().method() === 'POST');
    await sheet.getByRole('button', { name: 'Simpan' }).click();
    const res = await saved;
    expect(res.status()).toBe(201);
    const body = await res.json();
    expect(body.total_amount).toBe(80000); // AC-010-1: saved total
    expect(body.items).toHaveLength(4);
    expect(body.items[0]).toMatchObject({ name: 'Ayam', quantity: '0.5', unit: 'kg', price_basis: 'total', unit_price: 48000, subtotal: 24000 });
    expect(body.items[1]).toMatchObject({ name: 'Telur', price_basis: 'unit', unit_price: 28000, subtotal: 28000 });
    await expect(page.getByText('Tersimpan · Rp80.000')).toBeVisible();
    await expect(page).toHaveURL(`/h/${householdId}/settings`); // never left the page
  });

  test('AC-009-5: name and price suggestions — "te" → Telur pill fills name and Belanja Dapur; Rp28.000 first', async ({ page }, info) => {
    await register(page, newUser(info, 'suggest'));
    const householdId = await createHousehold(page, 'Keluarga Ani');
    await seedTransactions(page, householdId, [
      { category: 'Belanja Dapur', date: jakartaDate(-3), name: 'Telur', amount: 28000 },
      { category: 'Belanja Dapur', date: jakartaDate(-2), name: 'Telur', amount: 28000 },
      { category: 'Belanja Dapur', date: jakartaDate(-1), name: 'Telur', amount: 30000 },
      { category: 'Makan & Minum', date: jakartaDate(-1), name: 'Teh', amount: 10000 },
    ]);
    await page.reload(); // the categories of the sheet were loaded before the seed

    const sheet = await openEntry(page); // MT-LG-30
    await expect(sheet.getByLabel('Kategori')).toHaveValue(/.+/);
    const names = sheet.getByRole('group', { name: 'Saran nama barang' });
    await expect(names.getByRole('button')).toHaveText(['Telur', 'Teh']); // most frequent overall
    await sheet.getByLabel('Nama barang', { exact: true }).fill('te');
    await expect(names.getByRole('button')).toHaveText(['Telur', 'Teh']); // prefix, then frequency
    await names.getByRole('button', { name: 'Telur' }).click();
    await expect(sheet.getByLabel('Nama barang', { exact: true })).toHaveValue('Telur');
    await expect(sheet.getByLabel('Kategori').locator('option:checked')).toHaveText('Belanja Dapur');
    await expect(sheet.getByLabel('Harga', { exact: true })).toBeFocused();
    await expect(names).toHaveCount(0); // exact match: no more name pills

    const prices = sheet.getByRole('group', { name: 'Saran harga' });
    await expect(prices.getByRole('button')).toHaveText(['Rp28.000', 'Rp30.000']); // AC-009-5: Rp28.000 first
    await prices.getByRole('button', { name: 'Rp28.000' }).click();
    await expect(sheet.getByLabel('Harga', { exact: true })).toHaveValue('28000');
    await expect(sheet.getByText('= Rp28.000')).toBeVisible();
    await expect(prices).toHaveCount(0); // only while the price is empty

    await sheet.getByRole('button', { name: '+ Tambah item lain' }).click(); // a new item: household prices
    const second = sheet.getByRole('group', { name: 'Item 2' });
    await second.getByLabel('Nama barang', { exact: true }).fill('Kerupuk');
    await expect(second.getByRole('group', { name: 'Saran harga' }).getByRole('button').first()).toHaveText('Rp28.000');
  });
});
