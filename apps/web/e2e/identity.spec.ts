import { expect, newDevice, test } from './support/test';
import { createHousehold, expectOverview, renameHousehold } from './support/household';
import { expectDefaultCategories, jakartaDate, openCategories, seedTransactions } from './support/ledger';
import { expectOnLogin, expectOnboarding, formReady, login, logout, newUser, openForm, register } from './support/identity';
import { latestEmailTo, resetLinkFrom } from './support/mailpit';

// Identity journeys of the E2E smoke run (testing strategy §6, §8; ADR-0020).
// Scenario IDs (MT-ID-*, MT-HH-*) refer to docs/08-quality/manual-test-scenarios.md §1–§2.

test.describe('identity', () => {
  test('E2E-01: register → create household → default categories visible; reload; log out; log in', async ({ page }, info) => {
    const user = newUser(info, 'reg');

    await page.goto('/');
    await expectOnLogin(page); // MT-ID-01

    await register(page, user); // MT-ID-04, AC-001-1 → MT-HH-01 onboarding

    await page.getByLabel('Nama rumah tangga').fill('A'); // MT-HH-03, AC-003-3
    await page.getByRole('button', { name: 'Buat rumah tangga' }).click();
    await expect(page.getByText('Minimal 2 karakter.')).toBeVisible();
    await expect(page).toHaveURL('/onboarding');

    const householdId = await createHousehold(page, 'Keluarga Ani'); // MT-HH-02, AC-003-1
    await expect(page.getByRole('banner').getByText(`${user.fullName} · Pemilik`)).toBeVisible(); // SRS-HH-002
    await openCategories(page); // MT-LG-01, AC-003-2: default categories visible
    await expectDefaultCategories(page);
    await page.getByRole('navigation', { name: 'Navigasi rumah tangga' }).getByRole('link', { name: 'Ringkasan', exact: true }).click();
    await expect(page).toHaveURL(`/h/${householdId}/overview`);

    await page.reload(); // MT-ID-10, AC-002-3: the refresh cookie restores the session
    await expectOverview(page, 'Keluarga Ani');

    await page.goto('/onboarding'); // MT-HH-04, OQ-11: onboarding only without a household
    await expect(page).toHaveURL(`/h/${householdId}/overview`);

    await renameHousehold(page, 'Keluarga Ani', 'Rumah Ani'); // MT-HH-16, AC-008-1
    await expect(page.getByText('Kamu satu-satunya pemilik. Jadikan anggota lain pemilik dulu.')).toBeVisible(); // MT-HH-18, BR-013
    await expect(page.getByRole('button', { name: 'Keluar dari Rumah Ani' })).toBeDisabled();
    await page.getByRole('link', { name: '← Pengaturan' }).click();
    await page.getByRole('link', { name: 'Anggota & undangan' }).click(); // MT-HH-10, AC-007-1
    await expect(page.getByText(`${user.fullName} (kamu)`)).toBeVisible();
    await expect(page.getByRole('button', { name: /Keluarkan/ })).toHaveCount(0); // owners do not manage themselves here

    await logout(page); // MT-ID-12, AC-002-4: Pengaturan → Keluar (M6)
    await expectOnLogin(page);
    await page.goto('/');
    await expectOnLogin(page);

    await login(page, user.email, 'salah12345'); // MT-ID-07, AC-002-2
    await expect(page.getByText('Email atau kata sandi salah.')).toBeVisible();

    await login(page, user.email, user.password); // MT-ID-09, AC-002-1 → MT-HH-05: straight to the household
    await expect(page).toHaveURL(`/h/${householdId}/overview`);
    await expectOverview(page, 'Rumah Ani');
  });

  test('E2E-09: forgot password → reset link from Mailpit → new password works, old session signed out', async ({ page, browser }, info) => {
    const user = newUser(info, 'reset');
    await register(page, user); // the "old session" (MT-ID-17)

    const other = await newDevice(browser, info);
    try {
      const device = await other.newPage();
      await openForm(device, '/login');
      await device.getByRole('link', { name: 'Lupa kata sandi?' }).click();
      await expect(device).toHaveURL('/forgot-password');
      await formReady(device);
      await device.getByLabel('Email', { exact: true }).fill(user.email);
      await device.getByRole('button', { name: 'Kirim tautan' }).click();
      await expect(device.getByRole('heading', { name: 'Cek email kamu' })).toBeVisible(); // MT-ID-16

      const email = await latestEmailTo(user.email);
      expect(email.Subject).toBe('Atur ulang kata sandi Lumbung'); // AC-022-1
      const link = resetLinkFrom(email);

      await device.goto(link);
      await expect(device.getByRole('heading', { name: 'Buat kata sandi baru' })).toBeVisible();
      await expect(device).toHaveURL('/reset-password'); // MT-ID-18: token removed from the address bar
      await formReady(device);
      await device.getByLabel('Kata sandi baru').fill('barubaru123');
      await device.getByLabel('Ulangi kata sandi').fill('barubaru123');
      await device.getByRole('button', { name: 'Simpan kata sandi' }).click();
      await expect(device.getByRole('heading', { name: 'Kata sandi diganti' })).toBeVisible(); // MT-ID-20

      await page.reload(); // MT-ID-21, AC-022-4: the old session is signed out
      await expectOnLogin(page);

      await login(device, user.email, user.password); // MT-ID-22, AC-022-3
      await expect(device.getByText('Email atau kata sandi salah.')).toBeVisible();
      await login(device, user.email, 'barubaru123');
      await expectOnboarding(device, user);
    } finally {
      await other.close();
    }
  });

  test('US-023: change my name in Profil → header and member list follow (SRS-PRF-001)', async ({ page }, info) => {
    const user = newUser(info, 'profile');
    await register(page, user);
    const householdId = await createHousehold(page, 'Keluarga Ani');

    await page.getByRole('banner').getByRole('link', { name: `Profil ${user.fullName}` }).click(); // UX spec §2: avatar opens Profil
    await expect(page).toHaveURL(`/h/${householdId}/settings/profile`);
    await formReady(page);
    await expect(page.getByRole('heading', { name: 'Profil' })).toBeVisible();
    await expect(page.getByLabel('Email', { exact: true })).toBeDisabled(); // email changes are out of scope in MVP 1
    await expect(page.getByLabel('Email', { exact: true })).toHaveValue(user.email);

    const name = page.getByLabel('Nama', { exact: true });
    await name.fill('A');
    await page.getByRole('button', { name: 'Simpan' }).click();
    await expect(page.getByText('Minimal 2 karakter.')).toBeVisible();

    await name.fill('  Ani   Putri ');
    await page.getByRole('button', { name: 'Simpan' }).click();
    await expect(page.getByText('Profil disimpan.')).toBeVisible();
    await expect(name).toHaveValue('Ani Putri'); // the server's value is shown
    await expect(page.getByRole('banner').getByText('Ani Putri · Pemilik')).toBeVisible();

    await page.reload();
    await expect(page.getByLabel('Nama', { exact: true })).toHaveValue('Ani Putri');
    await page.getByRole('link', { name: '← Pengaturan' }).click();
    await page.getByRole('link', { name: 'Anggota & undangan' }).click();
    await expect(page.getByText('Ani Putri (kamu)')).toBeVisible();

    await expect(page.getByRole('main').getByRole('button', { name: 'Keluar', exact: true })).toHaveCount(0); // M6: not on Profil
    await page.getByRole('link', { name: '← Pengaturan' }).click();
    await page.getByRole('main').getByRole('button', { name: 'Keluar', exact: true }).click(); // US-002, M6: bottom of Pengaturan
    await expectOnLogin(page);
  });

  test('US-023: profile photo → header, member list and "Dicatat oleh"; wrong files rejected; remove (SRS-PRF-002..004)', async ({ page }, info) => {
    const user = newUser(info, 'photo');
    await register(page, user);
    const householdId = await createHousehold(page, 'Keluarga Ani');
    const [txId] = await seedTransactions(page, householdId, [{ category: 'Makan & Minum', date: jakartaDate(), name: 'Beras', amount: 75000 }]);

    await page.goto(`/h/${householdId}/settings/profile`);
    await formReady(page);
    const banner = page.getByRole('banner');
    const main = page.getByRole('main');
    await expect(main.locator('[data-avatar="initials"]')).toHaveText('AL'); // AC-023-1
    const editPhoto = main.getByRole('button', { name: 'Ubah foto profil' }); // M6: the avatar is the control
    await expect(editPhoto).toBeVisible();
    await expect(main.getByRole('button', { name: /foto/ })).toHaveCount(1); // no separate Tambah/Ganti/Hapus buttons

    // Picks a file in the hidden input; images are drawn in the page (no fixtures in the repo).
    const pick = (kind: 'landscape' | 'gif' | 'big') =>
      page.evaluate(async (kind) => {
        let file: File;
        if (kind === 'landscape') {
          const c = document.createElement('canvas');
          c.width = 2400;
          c.height = 1350;
          const g = c.getContext('2d')!;
          g.fillStyle = '#2a6f97';
          g.fillRect(0, 0, c.width, c.height);
          g.fillStyle = '#e76f51';
          g.beginPath();
          g.arc(1200, 675, 500, 0, Math.PI * 2);
          g.fill();
          const blob = await new Promise<Blob>((r) => c.toBlob((b) => r(b!), 'image/jpeg', 0.95));
          file = new File([blob], 'landscape.jpg', { type: 'image/jpeg' });
        } else if (kind === 'gif') {
          file = new File([new Uint8Array([71, 73, 70, 56, 57, 97])], 'anim.gif', { type: 'image/gif' });
        } else {
          file = new File([new Uint8Array(7 * 1024 * 1024)], 'big.jpg', { type: 'image/jpeg' });
        }
        const input = document.getElementById('profile-photo') as HTMLInputElement;
        const dt = new DataTransfer();
        dt.items.add(file);
        input.files = dt.files;
        input.dispatchEvent(new Event('change', { bubbles: true }));
      }, kind);

    await pick('gif'); // AC-023-3
    await expect(page.getByText('Format harus JPG, PNG, atau WebP.')).toBeVisible();
    await pick('big');
    await expect(page.getByText('Ukuran foto maksimal 5 MB.')).toBeVisible();
    await expect(banner.locator('[data-avatar="initials"]')).toBeVisible(); // nothing changed

    await pick('landscape'); // AC-023-2
    await expect(page.getByText('Foto profil disimpan.')).toBeVisible();
    await expect(main.locator('img[data-avatar="photo"]')).toBeVisible();
    await expect(banner.locator('img[data-avatar="photo"]')).toBeVisible();
    await editPhoto.click(); // with a photo the avatar opens a menu
    await expect(page.getByRole('menuitem', { name: 'Ganti foto' })).toBeVisible();
    await expect(page.getByRole('menuitem', { name: 'Hapus foto' })).toBeVisible();
    await page.keyboard.press('Escape');
    const size = await main.locator('img[data-avatar="photo"]').evaluate((img: HTMLImageElement) => [img.naturalWidth, img.naturalHeight]);
    expect(size).toEqual([256, 256]); // cropped square and resized

    await page.goto(`/h/${householdId}/settings/members`);
    await expect(main.locator('img[data-avatar="photo"]')).toBeVisible();
    await page.goto(`/h/${householdId}/transactions/${txId}`);
    await expect(main.locator('img[data-avatar="photo"]')).toBeVisible(); // "Dicatat oleh"
    // In-app navigation with the photo already cached shows a decoded image (M6 audit).
    await page.getByRole('link', { name: '← Transaksi' }).click();
    await page.getByRole('link', { name: /Beras/ }).click();
    const decoded = main.locator('img[data-avatar="photo"]');
    await expect(decoded).toBeVisible();
    expect(await decoded.evaluate((img: HTMLImageElement) => img.complete && img.naturalWidth)).toBe(256);

    await page.goto(`/h/${householdId}/settings/profile`); // AC-023-4
    await editPhoto.click();
    await page.getByRole('menuitem', { name: 'Hapus foto' }).click();
    await expect(page.getByText('Foto profil dihapus.')).toBeVisible();
    await expect(banner.locator('[data-avatar="initials"]')).toHaveText('AL');
    await expect(editPhoto).toBeVisible(); // without a photo a click opens the file picker directly
    await page.goto(`/h/${householdId}/settings/members`);
    await expect(main.locator('[data-avatar="initials"]')).toBeVisible();
    await expect(main.locator('img[data-avatar="photo"]')).toHaveCount(0);
  });
});
