import { createHousehold } from './support/household';
import { formReady, newUser, register } from './support/identity';
import { inviteLinkFrom, latestEmailTo } from './support/mailpit';
import { jakartaDate, seedTransactions } from './support/ledger';
import { expect, newDevice, test } from './support/test';

// Household journeys of the E2E smoke run (testing strategy §6, §8; ADR-0020).
// Scenario IDs (MT-HH-*) refer to docs/08-quality/manual-test-scenarios.md §2.

test.describe('household', () => {
  test('E2E-06 + E2E-08: invite by link → second user registers via the link → joins as member; member sees no owner actions, API says 403', async ({ page, browser }, info) => {
    const ani = newUser(info, 'owner');
    const budi = { ...newUser(info, 'member'), fullName: 'Budi Santoso' };

    await register(page, ani);
    const householdId = await createHousehold(page, 'Keluarga Ani');
    const [aniTx] = await seedTransactions(page, householdId, [{ category: 'Makan & Minum', date: jakartaDate(), name: 'Teh Ani', amount: 10000 }]);
    await page.getByRole('navigation', { name: 'Navigasi rumah tangga' }).getByRole('link', { name: 'Pengaturan' }).click();
    await page.getByRole('link', { name: 'Anggota & undangan' }).click();
    await page.getByRole('button', { name: 'Buat tautan undangan' }).click(); // MT-HH-22, AC-004-1
    const link = (await page.getByRole('status', { name: 'Tautan undangan' }).textContent()) ?? '';
    expect(link).toMatch(/\/invite#t=[A-Za-z0-9_-]{43}$/);
    await expect(page.getByText(/Berlaku sampai/)).toBeVisible();

    const other = await newDevice(browser, info);
    try {
      const device = await other.newPage();
      await device.goto(link); // MT-HH-24, AC-006-1: preview while logged out
      await expect(device).toHaveURL('/invite'); // the token leaves the address bar
      await expect(device.getByRole('heading', { name: 'Keluarga Ani' })).toBeVisible();
      await expect(device.getByText('Ani Lestari mengundangmu bergabung ke rumah tangga ini.')).toBeVisible();
      await device.getByRole('link', { name: 'Daftar' }).click();

      await expect(device).toHaveURL('/register'); // S-02 continues the pending invitation
      await formReady(device);
      await device.getByLabel('Nama lengkap').fill(budi.fullName);
      await device.getByLabel('Email', { exact: true }).fill(budi.email);
      await device.getByLabel('Kata sandi', { exact: true }).fill(budi.password);
      await device.getByRole('button', { name: 'Daftar' }).click();
      await expect(device).toHaveURL('/invite');
      await device.getByRole('button', { name: 'Gabung sebagai Budi Santoso' }).click(); // AC-006-2
      await expect(device).toHaveURL(`/h/${householdId}/overview`);
      await expect(device.getByRole('banner').getByText('Budi Santoso · Anggota')).toBeVisible();
      // AC-018-2 (member): no budget → info text, no CTA (MT-RP-02).
      const pace = device.getByRole('region', { name: /^Laju pengeluaran/ });
      await expect(pace.getByText('Pemilik rumah tangga belum mengatur anggaran bulan ini.')).toBeVisible();
      await expect(pace.getByRole('link', { name: 'Atur anggaran bulan ini' })).toHaveCount(0);

      // E2E-08: no owner actions for a member (SRS §4, MT-HH-13, MT-HH-19).
      await device.getByRole('navigation', { name: 'Navigasi rumah tangga' }).getByRole('link', { name: 'Pengaturan' }).click();
      await device.getByRole('link', { name: 'Anggota & undangan' }).click();
      await expect(device.getByText('Ani Lestari')).toBeVisible();
      await expect(device.getByRole('button', { name: /Keluarkan|Jadikan/ })).toHaveCount(0);
      await expect(device.getByRole('heading', { name: 'Undang anggota' })).toHaveCount(0);
      await device.getByRole('link', { name: '← Pengaturan' }).click();
      await device.getByRole('link', { name: 'Kategori' }).click(); // AC-014-4, OQ-06: categories are owner-only
      await expect(device.getByText('Hanya pemilik rumah tangga yang bisa mengubah kategori.')).toBeVisible();
      await expect(device.getByRole('button', { name: /Tambah|Ubah|Arsipkan/ })).toHaveCount(0);
      await device.getByRole('link', { name: '← Pengaturan' }).click();
      await device.getByRole('link', { name: 'Rumah tangga' }).click();
      await expect(device.getByText('Hanya pemilik yang bisa mengubah pengaturan ini.')).toBeVisible();
      await expect(device.getByLabel('Nama rumah tangga')).toBeDisabled();
      await expect(device.getByRole('button', { name: 'Simpan' })).toHaveCount(0);

      // E2E-08: a direct API call as the member is refused (AC-008-3).
      const status = await device.evaluate(async (id) => {
        const r = await fetch('/api/v1/auth/refresh', { method: 'POST', headers: { 'X-Requested-With': 'pfa-web' } });
        const { access_token } = (await r.json()) as { access_token: string };
        const res = await fetch(`/api/v1/households/${id}`, {
          method: 'PATCH',
          headers: { Authorization: `Bearer ${access_token}`, 'Content-Type': 'application/json' },
          body: JSON.stringify({ name: 'Punya Budi' }),
        });
        return res.status;
      }, householdId);
      expect(status).toBe(403);

      // E2E-08 / SRS §4 "Put monthly budget": a member reads budgets but cannot set them.
      await device.getByRole('navigation', { name: 'Navigasi rumah tangga' }).getByRole('link', { name: 'Anggaran' }).click();
      await expect(device.getByText('Pemilik rumah tangga belum mengatur anggaran bulan ini.')).toBeVisible();
      await expect(device.getByRole('button', { name: /Atur anggaran/ })).toHaveCount(0);

      // E2E-08 / AC-011-3, AC-012-3: a member sees the owner's transaction but cannot change it.
      await device.goto(`/h/${householdId}/transactions/${aniTx}`);
      await expect(device.getByText('Hanya Ani atau pemilik rumah tangga yang bisa mengubah transaksi ini.')).toBeVisible();
      await expect(device.getByRole('button', { name: /^(Ubah|Hapus)$/ })).toHaveCount(0);

      await device.goto(link); // MT-HH-25, AC-004-3: single use
      await expect(device.getByRole('heading', { name: 'Undangan tidak berlaku' })).toBeVisible();
    } finally {
      await other.close();
    }

    await page.reload(); // the owner sees the new member; the link is no longer pending
    await expect(page.getByText('Budi Santoso')).toBeVisible();
    await expect(page.getByText('Tidak ada undangan tertunda.')).toBeVisible();
  });

  test('E2E-07: invite by email (Mailpit) → accept → joins', async ({ page, browser }, info) => {
    const ani = newUser(info, 'mailowner');
    const dede = { ...newUser(info, 'invitee'), fullName: 'Dede Kurnia' };

    await register(page, ani);
    const householdId = await createHousehold(page, 'Keluarga Ani');
    await page.goto(`/h/${householdId}/settings/members`);
    await page.getByLabel('Atau undang lewat email').fill(dede.email); // MT-HH-33, AC-005-1
    await page.getByRole('button', { name: 'Kirim', exact: true }).click();
    await expect(page.getByText(`Undangan dikirim ke ${dede.email}.`)).toBeVisible();
    await expect(page.getByText(dede.email, { exact: true })).toBeVisible(); // pending row
    await expect(page.getByText(/terkirim/)).toBeVisible();

    const mail = await latestEmailTo(dede.email);
    expect(mail.Subject).toBe('Undangan bergabung ke Keluarga Ani di Lumbung');
    expect(mail.Text).toContain('Ani Lestari mengundangmu');
    const link = inviteLinkFrom(mail);

    const other = await newDevice(browser, info);
    try {
      const device = await other.newPage();
      await device.goto(link); // MT-HH-35, SRS-HH-012: masked hint for email invitations
      await expect(device.getByRole('heading', { name: 'Keluarga Ani' })).toBeVisible();
      await expect(device.getByText(/Undangan ini untuk .\*\*\*@mail\.test/)).toBeVisible();
      await device.getByRole('link', { name: 'Daftar' }).click();
      await formReady(device);
      await device.getByLabel('Nama lengkap').fill(dede.fullName);
      await device.getByLabel('Email', { exact: true }).fill(dede.email);
      await device.getByLabel('Kata sandi', { exact: true }).fill(dede.password);
      await device.getByRole('button', { name: 'Daftar' }).click();
      await expect(device).toHaveURL('/invite');
      await device.getByRole('button', { name: 'Gabung sebagai Dede Kurnia' }).click();
      await expect(device).toHaveURL(`/h/${householdId}/overview`);
      await expect(device.getByRole('banner').getByText('Dede Kurnia · Anggota')).toBeVisible();
    } finally {
      await other.close();
    }
  });
});
