'use client';

import { useTranslations } from 'next-intl';
import { useState } from 'react';
import { ApiError } from '@/shared/api/problem';
import { Button } from '@/shared/ui/button';
import { Notice } from '@/shared/ui/notice';
import { useCreateLinkInvitation, usePendingInvitations, useRevokeInvitation, type Household } from '../api/households';
import { formatJoined } from '../model/schemas';

/**
 * S-13 "Undang anggota" and "Undangan tertunda" (owner, US-004): create a link shown
 * once (AC-004-1), copy it, and revoke pending ones (AC-004-2). Email invitations
 * follow (US-005).
 */
export function InviteSection({ household }: { household: Household }) {
  const t = useTranslations('household.invitations');
  const te = useTranslations('errors');
  const create = useCreateLinkInvitation(household.id);
  const revoke = useRevokeInvitation(household.id);
  const pending = usePendingInvitations(household.id, true);
  const [url, setUrl] = useState<string | null>(null);
  const [notice, setNotice] = useState<{ tone: 'success' | 'danger'; text: string } | null>(null);

  const fail = (e: unknown) => {
    const code = e instanceof ApiError ? e.code : 'unknown';
    setNotice({ tone: 'danger', text: te.has(code) ? te(code) : te('unknown') });
  };

  const makeLink = async () => {
    setNotice(null);
    try {
      setUrl((await create.mutateAsync()).invitation_url);
    } catch (e) {
      fail(e);
    }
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

  const doRevoke = async (id: string) => {
    setNotice(null);
    try {
      await revoke.mutateAsync(id);
      setNotice({ tone: 'success', text: t('revoked') });
    } catch (e) {
      fail(e);
    }
  };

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
        <Button variant="secondary" onClick={() => void makeLink()} disabled={create.isPending}>
          {create.isPending ? t('creating') : t('create')}
        </Button>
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
            {pending.data.map((i) => (
              <li key={i.id} className="flex items-center gap-3 py-3">
                <span className="grid min-w-0 flex-1">
                  <span className="truncate text-label text-text">{i.email ?? t('linkKind')}</span>
                  <span className="text-caption text-text-muted">{t('validUntil', { date: formatJoined(i.expires_at, household.timezone) })}</span>
                </span>
                <Button size="sm" variant="danger" onClick={() => void doRevoke(i.id)} disabled={revoke.isPending}
                  aria-label={t('revokeFor', { date: formatJoined(i.expires_at, household.timezone) })}>
                  {t('revoke')}
                </Button>
              </li>
            ))}
          </ul>
        )}
      </section>
    </>
  );
}
