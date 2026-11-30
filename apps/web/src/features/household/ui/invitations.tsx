'use client';

import { useTranslations } from 'next-intl';
import { useState, type FormEvent } from 'react';
import { z } from 'zod';
import { ApiError } from '@/shared/api/problem';
import { Button } from '@/shared/ui/button';
import { Field, Input } from '@/shared/ui/field';
import { Notice } from '@/shared/ui/notice';
import {
  useCreateInvitation,
  usePendingInvitations,
  useResendInvitation,
  useRevokeInvitation,
  type Household,
  type InvitationCreated,
} from '../api/households';
import { formatJoined } from '../model/schemas';

const emailSchema = z.string().trim().min(1, 'required').max(254, 'too_long').pipe(z.email('invalid_format'));

/**
 * S-13 "Undang anggota" and "Undangan tertunda" (owner): a link shown once (US-004,
 * AC-004-1) or an email invitation (US-005, AC-005-1/2); pending invitations can be sent
 * again with a new token (AC-005-4) or revoked (AC-004-2).
 */
export function InviteSection({ household }: { household: Household }) {
  const t = useTranslations('household.invitations');
  const te = useTranslations('errors');
  const tf = useTranslations('household.fieldErrors');
  const create = useCreateInvitation(household.id);
  const resend = useResendInvitation(household.id);
  const revoke = useRevokeInvitation(household.id);
  const pending = usePendingInvitations(household.id, true);
  const [url, setUrl] = useState<string | null>(null);
  const [email, setEmail] = useState('');
  const [emailError, setEmailError] = useState<string | null>(null);
  const [notice, setNotice] = useState<{ tone: 'success' | 'danger' | 'info'; text: string } | null>(null);
  const date = (iso: string) => formatJoined(iso, household.timezone);

  const fail = (e: unknown) => {
    const code = e instanceof ApiError ? e.code : 'unknown';
    setNotice({ tone: 'danger', text: te.has(code) ? te(code) : te('unknown') });
  };

  /** Shows the outcome of a new or reissued invitation. */
  const show = (inv: InvitationCreated, resent: boolean) => {
    if (inv.kind === 'link') {
      setUrl(inv.invitation_url);
      if (resent) setNotice({ tone: 'success', text: t('linkReissued') });
      return;
    }
    setUrl(null);
    setNotice(inv.email_delivery === 'sent'
      ? { tone: 'success', text: t(resent ? 'emailResent' : 'emailSent', { email: inv.email ?? '' }) }
      : { tone: 'danger', text: t('emailFailed', { email: inv.email ?? '' }) });
  };

  const makeLink = async () => {
    setNotice(null);
    try {
      show(await create.mutateAsync(undefined), false);
    } catch (e) {
      fail(e);
    }
  };

  const sendEmail = async (e: FormEvent) => {
    e.preventDefault();
    setNotice(null);
    const parsed = emailSchema.safeParse(email);
    if (!parsed.success) return setEmailError(fieldMessage(parsed.error.issues[0]?.message));
    try {
      show(await create.mutateAsync(parsed.data), false);
      setEmail('');
    } catch (err) {
      const field = err instanceof ApiError ? err.fields?.find((f) => f.field === 'email') : undefined;
      if (field) return setEmailError(fieldMessage(field.code));
      fail(err);
    }
  };

  const fieldMessage = (code?: string) => {
    const key = `email.${code}`;
    return tf.has(key) ? tf(key) : code && tf.has(code) ? tf(code) : tf('invalid');
  };

  const copy = async () => {
    if (!url) return;
    try {
      await navigator.clipboard.writeText(url);
      setNotice({ tone: 'success', text: t('copied') });
    } catch {
      setNotice({ tone: 'danger', text: t('copyFailed') });
    }
  };

  const doResend = async (id: string) => {
    setNotice(null);
    try {
      show(await resend.mutateAsync(id), true);
    } catch (e) {
      fail(e);
    }
  };

  const doRevoke = async (id: string) => {
    setNotice(null);
    try {
      await revoke.mutateAsync(id);
      setNotice({ tone: 'success', text: t('revoked') });
    } catch (e) {
      fail(e);
    }
  };

  const busy = create.isPending || resend.isPending || revoke.isPending;
  return (
    <>
      <section className="grid gap-3 rounded-md border border-border bg-surface p-4 shadow-1 sm:p-6" aria-labelledby="invite-title">
        <h2 id="invite-title" className="text-heading text-text">{t('title')}</h2>
        {notice ? <Notice tone={notice.tone}>{notice.text}</Notice> : null}
        {url ? (
          <div className="grid gap-2 rounded-sm bg-info-soft p-3">
            <p className="text-body-sm font-semibold text-info-text">{t('createdTitle')}</p>
            <p className="text-caption text-info-text">{t('createdLead')}</p>
            <output aria-label={t('linkLabel')} className="block break-all rounded-sm bg-surface px-3 py-2 font-mono text-caption text-text">{url}</output>
            <Button variant="secondary" className="w-fit" onClick={() => void copy()}>{t('copy')}</Button>
          </div>
        ) : null}
        <Button variant="secondary" onClick={() => void makeLink()} disabled={busy}>
          {create.isPending && !email ? t('creating') : t('create')}
        </Button>
        <form className="grid gap-2 sm:grid-cols-[1fr_auto] sm:items-end" onSubmit={sendEmail} noValidate>
          <Field id="invite-email" label={t('emailLabel')} error={emailError ?? undefined}>
            {(aria) => (
              <Input {...aria} type="email" autoComplete="off" placeholder="nama@email.com" value={email}
                onChange={(e) => { setEmail(e.target.value); setEmailError(null); }} />
            )}
          </Field>
          <Button type="submit" disabled={busy} className={emailError ? 'sm:mb-6' : undefined}>
            {create.isPending && email ? t('sending') : t('send')}
          </Button>
        </form>
      </section>
      <section className="grid gap-2 rounded-md border border-border bg-surface p-4 shadow-1 sm:p-6" aria-labelledby="pending-title">
        <h2 id="pending-title" className="text-heading text-text">{t('pendingTitle')}</h2>
        {pending.isPending ? (
          <div className="h-16 animate-pulse rounded-sm bg-surface-muted" aria-busy="true" />
        ) : pending.isError ? (
          <Notice tone="danger">{te('internal_error')}</Notice>
        ) : pending.data.length === 0 ? (
          <p className="text-body-sm text-text-muted">{t('none')}</p>
        ) : (
          <ul className="grid divide-y divide-border">
            {pending.data.map((i) => {
              const who = i.email ?? t('linkKind');
              return (
                <li key={i.id} className="flex flex-wrap items-center gap-x-3 gap-y-2 py-3">
                  <span className="grid min-w-0 flex-1 basis-48">
                    <span className="truncate text-label text-text">{who}</span>
                    <span className="text-caption text-text-muted">
                      {t('validUntil', { date: date(i.expires_at) })}
                      {i.kind === 'email' ? ` · ${i.last_sent_at ? t('sentAt', { date: date(i.last_sent_at) }) : t('notSent')}` : ''}
                    </span>
                  </span>
                  <span className="flex gap-2">
                    <Button size="sm" variant="ghost" onClick={() => void doResend(i.id)} disabled={busy} aria-label={t('resendFor', { who })}>
                      {t('resend')}
                    </Button>
                    <Button size="sm" variant="danger" onClick={() => void doRevoke(i.id)} disabled={busy} aria-label={t('revokeFor', { who })}>
                      {t('revoke')}
                    </Button>
                  </span>
                </li>
              );
            })}
          </ul>
        )}
      </section>
    </>
  );
}
