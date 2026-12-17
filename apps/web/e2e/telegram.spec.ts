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

interface Sent {
  method: string;
  message_id: number;
  text: string;
  reply_markup?: { inline_keyboard: { text: string; callback_data: string }[][] };
}

/** Every call the bot made to the Telegram user's chat, once there are at least `n`. */
async function sentTo(page: Page, chat: number, n: number): Promise<Sent[]> {
  let sent: Sent[] = [];
  await expect
    .poll(async () => {
      const res = await page.request.get(`${fake}/sent?chat_id=${chat}`);
      sent = ((await res.json()) as { result: Sent[] }).result;
      return sent.length;
    })
    .toBeGreaterThanOrEqual(n);
  return sent;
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

  test('E2E-14 (US-028, US-030): a chat message is recorded, shows on the overview, and Batalkan removes it', async ({ page }, info) => {
    const tg = telegramUser(info);
    await register(page, newUser(info, 'chat'));
    const householdId = await createHousehold(page, 'Keluarga Ani');
    await page.goto(`/h/${householdId}/settings/profile`);
    const card = page.getByRole('region', { name: 'Telegram' });
    await card.getByRole('button', { name: 'Hubungkan Telegram' }).click();
    const code = new URL((await card.getByRole('link', { name: 'Buka Telegram' }).getAttribute('href')) ?? '').searchParams.get('start');
    await tell(page, tg, `/start ${code}`);
    await expect(card).toContainText(`@ani${tg}`, { timeout: 10_000 });

    // AC-028-1: recorded at once (a new household has no history, so the tag names the category)
    await tell(page, tg, 'teh 10k #makan');
    const recorded = (await sentTo(page, tg, 2)).at(-1)!;
    expect(recorded.method).toBe('sendMessage');
    expect(recorded.text).toContain('Tercatat · 1 item · Rp10.000');
    expect(recorded.text).toContain('Makan & Minum');
    const cancel = recorded.reply_markup?.inline_keyboard.flat().find((b) => b.text === 'Batalkan');
    expect(cancel?.callback_data).toMatch(/^x:/);

    // AC-028-7: the overview shows it like any other transaction
    await page.getByRole('navigation', { name: 'Navigasi rumah tangga' }).getByRole('link', { name: 'Ringkasan', exact: true }).click();
    const recent = page.getByRole('region', { name: 'Transaksi terakhir' });
    await expect(recent.getByRole('link', { name: /teh/i })).toContainText('Makan & Minum');
    await expect(page.getByRole('region', { name: /^Minggu ini/ })).toContainText('Rp10.000');

    // AC-030-1: Batalkan edits the reply and the transaction is gone from the web
    const press = await page.request.post(`${fake}/updates`, {
      data: { from_id: tg, first_name: 'Ani', username: `ani${tg}`, callback_data: cancel!.callback_data, message_id: recorded.message_id },
    });
    expect(press.ok()).toBeTruthy();
    const edited = (await sentTo(page, tg, 3)).at(-1)!;
    expect(edited.method).toBe('editMessageText');
    expect(edited.message_id).toBe(recorded.message_id);
    expect(edited.text).toBe('↩️ Dibatalkan: teh Rp10.000');
    await page.reload();
    await expect(page.getByRole('heading', { name: 'Belum ada transaksi' })).toBeVisible();
  });

  test('E2E-24 (SRS-PHO-006): a QRIS proof photo with a caption is recorded by chat', async ({ page }, info) => {
    const tg = telegramUser(info);
    await register(page, newUser(info, 'photo'));
    const householdId = await createHousehold(page, 'Keluarga Ani');
    await page.goto(`/h/${householdId}/settings/profile`);
    const card = page.getByRole('region', { name: 'Telegram' });
    await card.getByRole('button', { name: 'Hubungkan Telegram' }).click();
    const code = new URL((await card.getByRole('link', { name: 'Buka Telegram' }).getAttribute('href')) ?? '').searchParams.get('start');
    await tell(page, tg, `/start ${code}`);
    await expect(card).toContainText(`@ani${tg}`, { timeout: 10_000 });

    // the fake Bot API serves photos/qris-bensin.jpg; the fake OCR reads its fixture
    const res = await page.request.post(`${fake}/updates`, {
      data: { from_id: tg, first_name: 'Ani', username: `ani${tg}`, photo_name: 'qris-bensin', text: 'bensin #transportasi' },
    });
    expect(res.ok()).toBeTruthy();
    const recorded = (await sentTo(page, tg, 2)).at(-1)!;
    expect(recorded.text).toContain('Tercatat · 1 item · Rp100.000');
    expect(recorded.reply_markup?.inline_keyboard.flat().some((b) => b.text === 'Batalkan')).toBeTruthy();

    // shown on the web like any transaction, titled by the payee (the description, BR-039)
    await page.getByRole('navigation', { name: 'Navigasi rumah tangga' }).getByRole('link', { name: 'Ringkasan', exact: true }).click();
    const row = page.getByRole('region', { name: 'Transaksi terakhir' }).getByRole('link', { name: /SPBUPERTAMINA/ });
    await expect(row).toContainText('Transportasi');
    await expect(row).toContainText('Rp100.000');
  });

  test('E2E-15 (US-036): weekly recap on by default, delivered for the ended week, switched off in Profil', async ({ page }, info) => {
    const tg = telegramUser(info);
    await register(page, newUser(info, 'rekap'));
    const householdId = await createHousehold(page, 'Keluarga Ani');
    await page.goto(`/h/${householdId}/settings/profile`);
    const card = page.getByRole('region', { name: 'Telegram' });
    await card.getByRole('button', { name: 'Hubungkan Telegram' }).click();
    const code = new URL((await card.getByRole('link', { name: 'Buka Telegram' }).getAttribute('href')) ?? '').searchParams.get('start');
    await tell(page, tg, `/start ${code}`);
    await expect(card).toContainText(`@ani${tg}`, { timeout: 10_000 });

    // SRS-RCP-004: on by default, "Setiap Senin pukul 07.00"
    const recap = card.getByRole('group', { name: 'Rekap mingguan' });
    await expect(recap.getByRole('button', { name: 'Nyala' })).toHaveAttribute('aria-pressed', 'true');
    await expect(card).toContainText('Setiap Senin pukul 07.00');
    await expectAccessible(page, 'S-16 Telegram card with the recap switch');

    // AC-036-1/2 at the test clock: Monday 07:00 of this week has passed, so the recap of
    // the week before is due; the job runs now through the fake's control endpoint
    const run = await page.request.post(`${fake}/recap?chat_id=${tg}`);
    expect(run.ok()).toBeTruthy();
    const sent = await sentTo(page, tg, 2);
    expect(sent.at(-1)!.text).toMatch(/^📊 Rekap \d+ \w+ – \d+ \w+\nTerpakai Rp0 · target tidak dilacak/);

    // AC-036-5: switched off in Profil, kept after a reload, and nothing more is sent
    await recap.getByRole('button', { name: 'Mati' }).click();
    await expect(recap.getByRole('button', { name: 'Mati' })).toHaveAttribute('aria-pressed', 'true');
    await page.reload();
    await expect(page.getByRole('region', { name: 'Telegram' }).getByRole('group', { name: 'Rekap mingguan' }).getByRole('button', { name: 'Mati' })).toHaveAttribute('aria-pressed', 'true');
    expect((await page.request.post(`${fake}/recap?chat_id=${tg}`)).ok()).toBeTruthy();
    expect((await sentTo(page, tg, 2)).length).toBe(2);
  });
});
