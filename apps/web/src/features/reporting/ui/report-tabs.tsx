'use client';

import Link from 'next/link';
import { useTranslations } from 'next-intl';
import { cn } from '@/shared/lib/cn';

/** Mingguan | Bulanan switch of Laporan (prototype reportTabs); Bulanan opens the current budget period. */
export function ReportTabs({ householdId, active }: { householdId: string; active: 'weekly' | 'monthly' }) {
  const t = useTranslations('reporting.tabs');
  const tab = (key: 'weekly' | 'monthly', href: string) => (
    <Link
      href={href}
      aria-current={active === key ? 'page' : undefined}
      className={cn('rounded-sm px-4 py-2 text-center text-label', active === key ? 'bg-surface text-primary-text shadow-1' : 'text-text-muted hover:text-text')}
    >
      {t(key)}
    </Link>
  );
  return (
    <nav aria-label={t('label')} className="grid w-full grid-cols-2 gap-1 rounded-md bg-surface-muted p-1 sm:w-fit">
      {tab('weekly', `/h/${householdId}/reports/weekly`)}
      {tab('monthly', `/h/${householdId}/reports/monthly`)}
    </nav>
  );
}
