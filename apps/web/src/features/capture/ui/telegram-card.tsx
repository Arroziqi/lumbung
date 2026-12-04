'use client';

import QRCode from 'qrcode';
import { useTranslations } from 'next-intl';
import { useEffect, useState } from 'react';
import { ApiError } from '@/shared/api/problem';
import { Button } from '@/shared/ui/button';
import { ConfirmDialog } from '@/shared/ui/confirm-dialog';
import { Notice } from '@/shared/ui/notice';
import { useCreateLinkCode, useSetRecap, useTelegramStatus, useUnlinkTelegram, type TelegramLinkCode } from '../api/telegram';
import { remaining } from '../model/telegram';

const dateFmt = new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short', year: 'numeric' });

/**
 * S-16 Telegram card (UX spec MVP 2 §3.2, US-024): not linked → **Hubungkan Telegram**;
 * code shown → **Buka Telegram**, its QR code, a 10-minute countdown and **Buat kode
 * baru**, polling until the link appears; linked → name, date, **Putuskan** and the
 * **Rekap mingguan** switch (SRS-RCP-004). Hidden
 * when chat is not configured (SRS-CHN-011).
 */
export function TelegramCard() {
  const t = useTranslations('capture.telegram');
  const [code, setCode] = useState<TelegramLinkCode | null>(null);
  const [receivedAt, setReceivedAt] = useState(0);
  const [now, setNow] = useState(() => Date.now());
  const [qr, setQr] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [confirming, setConfirming] = useState(false);
  const left = code ? remaining(code.expires_at, receivedAt, now) : 0;
  const status = useTelegramStatus(code !== null && left > 0);
  const create = useCreateLinkCode();
  const unlink = useUnlinkTelegram();
  const recap = useSetRecap();
  const link = status.data?.link ?? null;

  useEffect(() => {
    if (!code || left <= 0) return;
    const id = window.setInterval(() => setNow(Date.now()), 1000);
    return () => window.clearInterval(id);
  }, [code, left]);

  useEffect(() => {
    if (!code) return;
    let live = true;
    void QRCode.toDataURL(code.deep_link, { margin: 1, width: 176, errorCorrectionLevel: 'M' }).then((url) => live && setQr(url));
    return () => { live = false; };
  }, [code]);

  useEffect(() => {
    if (link && code) setCode(null); // eslint-disable-line react-hooks/set-state-in-effect -- the link completed: back to the linked state
  }, [link, code]);

  if (status.isPending || !status.data?.available) return null;

  const makeCode = () => {
    setError(null);
    create.mutate(undefined, {
      onSuccess: (c) => {
        const at = Date.now();
        setQr(null);
        setNow(at);
        setReceivedAt(at);
        setCode(c);
      },
      onError: (err) => setError(err instanceof ApiError && err.code === 'rate_limited' ? t('rateLimited') : t('failed')),
    });
  };

  let body;
  if (link) {
    body = (
      <>
        <dl className="grid gap-1 text-body-sm">
          <div className="flex justify-between gap-3"><dt className="text-text-muted">{t('account')}</dt><dd className="font-semibold text-text">{link.username ? `@${link.username}` : link.name}</dd></div>
          <div className="flex justify-between gap-3"><dt className="text-text-muted">{t('since')}</dt><dd className="text-text">{dateFmt.format(new Date(link.linked_at))}</dd></div>
        </dl>
        <div>
          <Button type="button" variant="danger" size="sm" onClick={() => setConfirming(true)}>{t('unlink')}</Button>
        </div>
        <fieldset className="grid gap-1.5 border-t border-border pt-3">
          <legend className="text-label text-text">{t('recap')}</legend>
          <div role="group" aria-label={t('recap')} className="flex rounded-sm bg-surface-muted p-1">
            {([true, false] as const).map((on) => (
              <button key={String(on)} type="button" aria-pressed={link.recap_enabled === on} disabled={recap.isPending}
                onClick={() => { if (link.recap_enabled !== on) recap.mutate(on); }}
                className="min-h-11 flex-1 rounded-xs text-body-sm text-text-muted aria-pressed:bg-surface aria-pressed:font-semibold aria-pressed:text-text aria-pressed:shadow-1 focus-visible:outline-2 focus-visible:outline-focus-ring">
                {t(on ? 'recapOn' : 'recapOff')}
              </button>
            ))}
          </div>
          <p className="text-caption text-text-muted">{t('recapLead')}</p>
          {recap.isError ? <Notice tone="danger">{t('recapFailed')}</Notice> : null}
        </fieldset>
        <ConfirmDialog open={confirming} title={t('unlinkTitle')} confirmLabel={t('unlink')} cancelLabel={t('cancel')} danger busy={unlink.isPending}
          onCancel={() => setConfirming(false)}
          onConfirm={() => unlink.mutate(undefined, { onSettled: () => setConfirming(false) })}>
          <p className="text-body-sm text-text">{t('unlinkBody')}</p>
        </ConfirmDialog>
      </>
    );
  } else if (code && left > 0) {
    const mm = Math.floor(left / 60);
    const ss = String(left % 60).padStart(2, '0');
    body = (
      <>
        <p className="text-body-sm text-text">{t('codeLead')}</p>
        <div className="flex flex-wrap items-center gap-4">
          <a href={code.deep_link} target="_blank" rel="noopener noreferrer"
            className="inline-flex min-h-11 items-center rounded-sm bg-primary px-4 text-body-sm font-semibold text-on-primary hover:bg-primary-hover focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus-ring">
            {t('open')}
          </a>
          {/* A data URL made in the browser: nothing for next/image to optimize. The image
              carries its own light quiet zone, so it scans in the dark theme too. */}
          {/* eslint-disable-next-line @next/next/no-img-element */}
          {qr ? <img src={qr} width={176} height={176} alt={t('qrAlt')} className="rounded-sm border border-border" /> : null}
        </div>
        <p className="text-caption text-text-muted" role="timer" aria-live="off">{t('expires', { time: `${mm}:${ss}` })}</p>
        <div><Button type="button" variant="ghost" size="sm" onClick={makeCode} disabled={create.isPending}>{t('newCode')}</Button></div>
      </>
    );
  } else {
    body = (
      <>
        <p className="text-body-sm text-text">{code ? t('expired') : t('lead')}</p>
        <div><Button type="button" onClick={makeCode} disabled={create.isPending}>{code ? t('newCode') : t('connect')}</Button></div>
      </>
    );
  }

  return (
    <section aria-labelledby="tg-title" className="grid gap-3 rounded-md border border-border bg-surface p-4 shadow-1">
      <h2 id="tg-title" className="text-heading text-text">{t('title')}</h2>
      {body}
      {error ? <Notice tone="danger">{error}</Notice> : null}
    </section>
  );
}
