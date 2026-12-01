'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { useTranslations } from 'next-intl';
import type { ReactNode } from 'react';
import { ApiError } from '@/shared/api/problem';
import { BRAND } from '@/shared/config';
import { Avatar } from '@/shared/ui/avatar';
import { Button } from '@/shared/ui/button';
import { LogoMark } from '@/shared/ui/logo';
import { Notice } from '@/shared/ui/notice';
import { SessionGate, useLogout, type User } from '@/features/identity';
import { RecordExpenseButton } from '@/features/ledger';
import { useHousehold, type Household } from '../api/households';

interface ShellProps {
  householdId: string;
  /** Page title; sub-pages of Pengaturan get a back link. */
  back?: { href: string; label: string };
  children: (household: Household, me: User) => ReactNode;
}

/**
 * Frame of the signed-in app at /h/{householdId} (UX spec §2). Navigation items are
 * added as their screens land (M2–M4). A household the user is not a member of is
 * reported as not found (SRS-HH-013).
 */
export function HouseholdShell(props: ShellProps) {
  return <SessionGate>{(me) => <Shell {...props} me={me} />}</SessionGate>;
}

function Shell({ householdId, back, children, me }: ShellProps & { me: User }) {
  const t = useTranslations('household');
  const logout = useLogout();
  const path = usePathname();
  const navLink = 'shrink-0 whitespace-nowrap rounded-sm px-3 py-2 text-label text-text hover:bg-surface-muted aria-[current=page]:bg-primary-soft aria-[current=page]:text-primary-text';
  const overview = `/h/${householdId}/overview`;
  const settings = `/h/${householdId}/settings`;
  const transactions = `/h/${householdId}/transactions`;
  const budgets = `/h/${householdId}/budgets`;
  const reports = `/h/${householdId}/reports`;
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
    body = children(hh.data, me);
  }

  const role = hh.data ? t(`roles.${hh.data.my_role}`) : '';
  const userName = me.full_name;
  return (
    <div className="min-h-dvh bg-bg">
      <header className="border-b border-border bg-surface">
        <div className="mx-auto flex max-w-5xl flex-wrap items-center gap-x-3 gap-y-1 px-4 py-3">
          <Link href={`/h/${householdId}/overview`} className="flex items-center gap-2" aria-label={`${BRAND} — ${t('overview.title')}`}>
            <LogoMark size={32} />
            <span className="hidden text-title text-text sm:inline">{BRAND}</span>
          </Link>
          <div className="min-w-0 grow">
            {hh.data ? <p className="truncate text-label text-text">{hh.data.name}</p> : null}
            <p className="truncate text-caption text-text-muted">{role ? `${userName} · ${role}` : userName}</p>
          </div>
          <nav aria-label={t('nav.label')} className="order-last -mx-3 flex w-[calc(100%+1.5rem)] items-center gap-1 overflow-x-auto sm:order-none sm:mx-0 sm:w-auto">
            <Link className={navLink} href={overview} aria-current={path === overview ? 'page' : undefined}>{t('overview.title')}</Link>
            <Link className={navLink} href={transactions} aria-current={path.startsWith(transactions) ? 'page' : undefined}>{t('nav.transactions')}</Link>
            <Link className={navLink} href={budgets} aria-current={path.startsWith(budgets) ? 'page' : undefined}>{t('nav.budgets')}</Link>
            <Link className={navLink} href={reports} aria-current={path.startsWith(reports) ? 'page' : undefined}>{t('nav.reports')}</Link>
            <Link className={navLink} href={settings} aria-current={path.startsWith(settings) ? 'page' : undefined}>{t('settings.title')}</Link>
          </nav>
          {hh.data ? <RecordExpenseButton householdId={hh.data.id} timeZone={hh.data.timezone} /> : null}
          <Link href={`${settings}/profile`} className="rounded-full focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus-ring">
            {/* The name comes from hidden text, not aria-label: the initials are visible text, and a
                label that does not contain them fails WCAG 2.5.3 (label in name). */}
            <span className="sr-only">{t('profileLink', { name: userName })}</span>
            <Avatar name={userName} src={me.avatar_url} size="sm" />
          </Link>
          <Button variant="ghost" size="sm" onClick={() => logout.mutate()} disabled={logout.isPending}>{t('logout')}</Button>
        </div>
      </header>
      <main className="mx-auto grid max-w-3xl gap-4 p-4 sm:p-6">
        {back ? <Link className="w-fit text-body-sm font-semibold text-primary-text hover:underline" href={back.href}>← {back.label}</Link> : null}
        {body}
      </main>
    </div>
  );
}
