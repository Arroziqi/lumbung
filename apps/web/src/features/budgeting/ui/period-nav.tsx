'use client';

import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useTranslations } from 'next-intl';
import { useEffect } from 'react';
import { usePeriodSettings, usePeriodsAround } from '../api/periods';
import { formatPeriodLabel, isMonthKey, keyStart } from '../model/period';

const linkClass = 'rounded-sm px-3 py-2 text-label text-primary-text hover:bg-surface-muted';

/**
 * Previous / next budget period with the period's label (BR-032 rule 2: the month name
 * for start day 1, otherwise the range; a transition period is marked). Used by S-10 and
 * S-12. hrefOf builds the link of a period key.
 */
export function PeriodNav({ householdId, period, hrefOf }: { householdId: string; period: string; hrefOf: (key: string) => string }) {
  const t = useTranslations('budgeting.period');
  const q = usePeriodsAround(householdId, period);
  const cur = q.data?.current;
  const month = isMonthKey(period);
  const label = cur ? formatPeriodLabel(cur) : month ? formatPeriodLabel({ period, start: keyStart(period), end: keyStart(period) }) : '…';
  return (
    <nav aria-label={t('nav')} className="flex items-center justify-between rounded-md border border-border bg-surface px-2 py-1 shadow-1">
      {q.data?.prev ? (
        <Link className={linkClass} href={hrefOf(q.data.prev.period)} aria-label={t(isMonthKey(q.data.prev.period) && month ? 'prevMonth' : 'prev')}>‹</Link>
      ) : <span className="px-3 py-2" />}
      <h2 className="grid justify-items-center text-label text-text">
        <span>{label}</span>
        {cur?.is_transition ? <span className="rounded-full bg-info-soft px-2 py-0.5 text-caption font-semibold text-info-text">{t('transitionBadge', { days: cur.day_count })}</span> : null}
      </h2>
      {q.data?.next ? (
        <Link className={linkClass} href={hrefOf(q.data.next.period)} aria-label={t(isMonthKey(q.data.next.period) && month ? 'nextMonth' : 'next')}>›</Link>
      ) : <span className="px-3 py-2" />}
    </nav>
  );
}

/** Opens the household's current budget period (S-10, S-12 index routes). */
export function CurrentPeriodRedirect({ householdId, hrefOf }: { householdId: string; hrefOf: (key: string) => string }) {
  const router = useRouter();
  const settings = usePeriodSettings(householdId);
  const key = settings.data?.current_period.period;
  useEffect(() => {
    if (key) router.replace(hrefOf(key));
  }, [key, hrefOf, router]);
  return null;
}
