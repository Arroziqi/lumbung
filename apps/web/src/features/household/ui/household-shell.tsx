'use client';

import Link from 'next/link';
import { usePathname } from 'next/navigation';
import { useTranslations } from 'next-intl';
import type { ReactNode } from 'react';
import { ApiError } from '@/shared/api/problem';
import { BRAND } from '@/shared/config';
import { Avatar } from '@/shared/ui/avatar';
import { Button } from '@/shared/ui/button';
import { Icon, type IconName } from '@/shared/ui/icon';
import { LogoMark } from '@/shared/ui/logo';
import { Notice } from '@/shared/ui/notice';
import { SessionGate, type User } from '@/features/identity';
import { RecordExpenseButton } from '@/features/ledger';
import { useHousehold, type Household } from '../api/households';

interface ShellProps {
  householdId: string;
  /** Page title; sub-pages of Pengaturan get a back link. */
  back?: { href: string; label: string };
  children: (household: Household, me: User) => ReactNode;
}

/**
 * Frame of the signed-in app at /h/{householdId} (UX spec §2, §3.4; M6). Phones and tablets (< lg)
 * get a slim top bar (mark, household, avatar), a bottom navigation bar with icons and a
 * floating "+ Catat" button; desktops (lg and up) keep the navigation and "+ Catat" in the
 * header. Logging out lives at the bottom of Pengaturan. A household the user is not a
 * member of is reported as not found (SRS-HH-013).
 */
export function HouseholdShell(props: ShellProps) {
  return <SessionGate>{(me) => <Shell {...props} me={me} />}</SessionGate>;
}

function Shell({ householdId, back, children, me }: ShellProps & { me: User }) {
  const t = useTranslations('household');
  const path = usePathname();
  const overview = `/h/${householdId}/overview`;
  const settings = `/h/${householdId}/settings`;
  const items: { href: string; label: string; icon: IconName; current: boolean }[] = [
    { href: overview, label: t('overview.title'), icon: 'home', current: path === overview },
    { href: `/h/${householdId}/transactions`, label: t('nav.transactions'), icon: 'list', current: path.startsWith(`/h/${householdId}/transactions`) },
    { href: `/h/${householdId}/budgets`, label: t('nav.budgets'), icon: 'wallet', current: path.startsWith(`/h/${householdId}/budgets`) },
    { href: `/h/${householdId}/reports`, label: t('nav.reports'), icon: 'chart', current: path.startsWith(`/h/${householdId}/reports`) },
    { href: settings, label: t('settings.title'), icon: 'settings', current: path.startsWith(settings) },
  ];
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
      <header className="sticky top-0 z-20 border-b border-border bg-surface">
        <div className="mx-auto flex max-w-5xl items-center gap-3 px-4 py-3">
          <Link href={`/h/${householdId}/overview`} className="flex items-center gap-2" aria-label={`${BRAND} — ${t('overview.title')}`}>
            <LogoMark size={32} />
            <span className="hidden text-title text-text sm:inline">{BRAND}</span>
          </Link>
          <div className="min-w-0 grow">
            {hh.data ? <p className="truncate text-label text-text">{hh.data.name}</p> : null}
            <p className="truncate text-caption text-text-muted">{role ? `${userName} · ${role}` : userName}</p>
          </div>
          {/* Desktops: navigation in the header. Phones and tablets get the bottom bar below; only
              one of the two is displayed, so one "Navigasi rumah tangga" exists at a time. */}
          <nav aria-label={t('nav.label')} className="hidden items-center gap-1 lg:flex">
            {items.map((it) => (
              <Link
                key={it.href}
                className="whitespace-nowrap rounded-sm px-3 py-2 text-label text-text hover:bg-surface-muted aria-[current=page]:bg-primary-soft aria-[current=page]:text-primary-text"
                href={it.href}
                aria-current={it.current ? 'page' : undefined}
              >
                {it.label}
              </Link>
            ))}
          </nav>
          {hh.data ? <RecordExpenseButton householdId={hh.data.id} timeZone={hh.data.timezone} /> : null}
          <Link href={`${settings}/profile`} className="rounded-full focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus-ring">
            {/* The name comes from hidden text, not aria-label: the initials are visible text, and a
                label that does not contain them fails WCAG 2.5.3 (label in name). */}
            <span className="sr-only">{t('profileLink', { name: userName })}</span>
            <Avatar name={userName} src={me.avatar_url} size="md" />
          </Link>
        </div>
      </header>
      <main className="mx-auto grid max-w-3xl gap-4 p-4 pb-[calc(var(--lb-nav-bottom-height)+var(--lb-nav-fab-size)+2rem)] sm:p-6 lg:pb-6">
        {back ? <Link className="w-fit text-body-sm font-semibold text-primary-text hover:underline" href={back.href}>← {back.label}</Link> : null}
        {body}
      </main>
      <nav
        aria-label={t('nav.label')}
        className="fixed inset-x-0 bottom-0 z-20 grid h-[calc(var(--lb-nav-bottom-height)+env(safe-area-inset-bottom))] grid-cols-5 border-t border-border bg-surface pb-[env(safe-area-inset-bottom)] lg:hidden"
      >
        {items.map((it) => (
          <Link
            key={it.href}
            href={it.href}
            aria-current={it.current ? 'page' : undefined}
            className="flex min-w-0 flex-col items-center justify-center gap-0.5 px-1 text-micro text-text-muted focus-visible:outline-2 focus-visible:-outline-offset-2 focus-visible:outline-focus-ring aria-[current=page]:font-semibold aria-[current=page]:text-primary-text"
          >
            <Icon name={it.icon} size="lg" />
            <span className="max-w-full truncate">{it.label}</span>
          </Link>
        ))}
      </nav>
    </div>
  );
}
