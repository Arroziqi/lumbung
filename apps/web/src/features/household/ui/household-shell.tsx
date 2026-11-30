'use client';

import Link from 'next/link';
import { useTranslations } from 'next-intl';
import type { ReactNode } from 'react';
import { ApiError } from '@/shared/api/problem';
import { BRAND } from '@/shared/config';
import { Button } from '@/shared/ui/button';
import { LogoMark } from '@/shared/ui/logo';
import { Notice } from '@/shared/ui/notice';
import { useHousehold, type Household } from '../api/households';

interface ShellProps {
  householdId: string;
  userName: string;
  onLogout: () => void;
  loggingOut?: boolean;
  children: (household: Household) => ReactNode;
}

/**
 * Frame of the signed-in app at /h/{householdId} (UX spec §2). Navigation items are
 * added as their screens land (M2–M4). A household the user is not a member of is
 * reported as not found (SRS-HH-013).
 */
export function HouseholdShell({ householdId, userName, onLogout, loggingOut, children }: ShellProps) {
  const t = useTranslations('household');
  const te = useTranslations('errors');
  const hh = useHousehold(householdId);

  let body: ReactNode;
  if (hh.isPending) {
    body = (
      <div className="grid gap-4" aria-busy="true" aria-label={t('loading')}>
        <div className="h-24 animate-pulse rounded-md bg-surface-muted" />
        <div className="h-40 animate-pulse rounded-md bg-surface-muted" />
      </div>
    );
  } else if (hh.isError) {
    const notFound = hh.error instanceof ApiError && hh.error.code === 'not_found';
    body = (
      <section className="grid gap-3 rounded-md border border-border bg-surface p-6 shadow-1">
        <Notice tone="danger">{notFound ? t('notFound') : te('internal_error')}</Notice>
        {notFound ? (
          <Link className="font-semibold text-primary-text hover:underline" href="/">{t('backHome')}</Link>
        ) : (
          <Button variant="secondary" onClick={() => void hh.refetch()}>{t('retry')}</Button>
        )}
      </section>
    );
  } else {
    body = children(hh.data);
  }

  const role = hh.data ? t(`roles.${hh.data.my_role}`) : '';
  return (
    <div className="min-h-dvh bg-bg">
      <header className="border-b border-border bg-surface">
        <div className="mx-auto flex max-w-5xl items-center gap-3 px-4 py-3">
          <Link href={`/h/${householdId}/overview`} className="flex items-center gap-2" aria-label={`${BRAND} — ${t('overview.title')}`}>
            <LogoMark size={32} />
            <span className="hidden text-title text-text sm:inline">{BRAND}</span>
          </Link>
          <div className="min-w-0 grow">
            {hh.data ? <p className="truncate text-label text-text">{hh.data.name}</p> : null}
            <p className="truncate text-caption text-text-muted">{role ? `${userName} · ${role}` : userName}</p>
          </div>
          <Button variant="ghost" size="sm" onClick={onLogout} disabled={loggingOut}>{t('logout')}</Button>
        </div>
      </header>
      <main className="mx-auto grid max-w-5xl gap-4 p-4 sm:p-6">{body}</main>
    </div>
  );
}
