import type { Page } from '@playwright/test';
import { expectAccessible } from './support/a11y';
import { createHousehold } from './support/household';
import { newUser, register } from './support/identity';
import { expect, test } from './support/test';

// MVP 2 Telegram linking (delivery plan MVP 2 §M9.3; UX spec MVP 2 §3.2 S-16). The API
// runs with the fake Bot API (ADR-0029): the spec plays the Telegram user through its
// control endpoints, behind the web origin's /api/v1 rewrite.

const fake = '/api/v1/_test/telegram';

/** A Telegram user ID of its own per test and project (the fake is shared by the run). */
function telegramUser(info: { project: { name: string }; workerIndex: number }): number {
  return 700_000_000 + (info.project.name === 'mobile' ? 0 : 1) * 1_000_000 + info.workerIndex * 1000 + Math.floor(Math.random() * 1000);
}

async function tell(page: Page, from: number, text: string) {
  const res = await page.request.post(`${fake}/updates`, { data: { from_id: from, first_name: 'Ani', username: `ani${from}`, text } });
  expect(res.ok()).toBeTruthy();
}

/** The bot's last reply to the Telegram user, once there are at least `n`. */
async function lastReply(page: Page, chat: number, n: number): Promise<string> {
  let text = '';
  await expect
    .poll(async () => {
      const res = await page.request.get(`${fake}/sent?chat_id=${chat}`);
      const sent = ((await res.json()) as { result: { text: string }[] }).result;
      text = sent.at(-1)?.text ?? '';
      return sent.length;
    })
    .toBeGreaterThanOrEqual(n);
  return text;
}

test.describe('telegram', () => {
  test('E2E-13 (US-024): link through the bot, the card updates, unlink in Profil and with /putus', async ({ page }, info) => {
    const tg = telegramUser(info);
    await register(page, newUser(info, 'telegram'));
    const householdId = await createHousehold(page, 'Keluarga Ani');
    await page.goto(`/h/${householdId}/settings/profile`);
    const card = page.getByRole('region', { name: 'Telegram' });
    await expect(card).toContainText('Catat pengeluaran lewat chat');

    // an unlinked Telegram user gets the instructions (AC-025-1)
    await tell(page, tg, 'teh 10k');
    expect(await lastReply(page, tg, 1)).toContain('Hubungkan dulu akun Telegram kamu');

    // AC-024-1: code → deep link and QR, 10 minutes
    await card.getByRole('button', { name: 'Hubungkan Telegram' }).click();
    const open = card.getByRole('link', { name: 'Buka Telegram' });
    const href = (await open.getAttribute('href')) ?? '';
    const link = new URL(href);
    expect(link.host).toBe('t.me');
    expect(link.pathname).toBe('/lumbung_test_bot');
    const code = link.searchParams.get('start') ?? '';
    expect(code).toMatch(/^[A-Za-z0-9_-]{22}$/);
    await expect(card.getByRole('img', { name: 'Kode QR untuk membuka bot Lumbung di Telegram' })).toBeVisible();
    await expect(card.getByRole('timer')).toHaveText(/^Berlaku (10:00|9:\d\d) lagi$/);
    await expectAccessible(page, 'S-16 Telegram card with a code');

    // AC-024-2: Start in Telegram → the bot confirms, the card switches without a reload
    await tell(page, tg, `/start ${code}`);
    expect(await lastReply(page, tg, 2)).toBe('Terhubung ke Keluarga Ani sebagai Ani Lestari. Coba kirim teh 10k.');
    await expect(card).toContainText(`@ani${tg}`, { timeout: 10_000 });
    await expect(card).toContainText('Terhubung sejak');

    // AC-024-8: Putuskan in Profil
    await card.getByRole('button', { name: 'Putuskan' }).click();
    const dialog = page.getByRole('dialog', { name: 'Putuskan Telegram?' });
    await dialog.getByRole('button', { name: 'Putuskan' }).click();
    await expect(card.getByRole('button', { name: 'Hubungkan Telegram' })).toBeVisible();
    await tell(page, tg, 'teh 10k');
    expect(await lastReply(page, tg, 3)).toContain('Hubungkan dulu akun Telegram kamu');

    // AC-024-7: link again, then /putus from the bot
    await card.getByRole('button', { name: 'Hubungkan Telegram' }).click();
    const again = new URL((await card.getByRole('link', { name: 'Buka Telegram' }).getAttribute('href')) ?? '').searchParams.get('start');
    await tell(page, tg, `/start ${again}`);
    await expect(card).toContainText(`@ani${tg}`, { timeout: 10_000 });
    await tell(page, tg, '/putus');
    expect(await lastReply(page, tg, 5)).toBe('Akun Telegram kamu sudah diputus dari Lumbung.');
    await page.reload();
    await expect(page.getByRole('region', { name: 'Telegram' }).getByRole('button', { name: 'Hubungkan Telegram' })).toBeVisible();
  });
});
