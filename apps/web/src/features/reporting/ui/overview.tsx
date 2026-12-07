'use client';

import Link from 'next/link';
import { useTranslations } from 'next-intl';
import type { ReactNode } from 'react';
import { formatRange, isMonthKey } from '@/features/budgeting';
import { CategoryIcon, openIncomeEntry } from '@/features/ledger';
import { cn } from '@/shared/lib/cn';
import { formatIDR } from '@/shared/lib/money';
import { Button } from '@/shared/ui/button';
import { Icon } from '@/shared/ui/icon';
import { Notice } from '@/shared/ui/notice';
import { useDashboard, type Dashboard, type Week } from '../api/dashboard';
import { formatDate, formatDay, formatMonthName, formatPercent, formatWeek, monthProgress, paceVerdict } from '../model/format';
import { CategoryBars } from './category-bars';
import { PaceChart } from './pace-chart';

const card = 'grid gap-3 rounded-md border border-border bg-surface p-4 shadow-1 sm:p-6';

interface Props {
  householdId: string;
  householdName: string;
  isOwner: boolean;
}

/**
 * S-05 Ringkasan (US-018, UX spec §3.1): week card, pace card with the one insight chart,
 * latest 5 transactions, week-over-week change and this month's categories. Every figure
 * is the server's (SRS-RPT-001); the page only formats it.
 */
export function Overview({ householdId, householdName, isOwner }: Props) {
  const t = useTranslations('reporting');
  const te = useTranslations('errors');
  const q = useDashboard(householdId);

  let body: ReactNode;
  if (q.isPending) {
    body = (
      <div className="grid gap-4 md:grid-cols-2" aria-busy="true" aria-label={t('loading')}>
        <div className="h-48 animate-pulse rounded-md bg-surface-muted" />
        <div className="h-48 animate-pulse rounded-md bg-surface-muted" />
        <div className="h-40 animate-pulse rounded-md bg-surface-muted md:col-span-2" />
      </div>
    );
  } else if (q.isError) {
    body = (
      <section className={card}>
        <Notice tone="danger">{te('internal_error')}</Notice>
        <Button className="w-fit" variant="secondary" onClick={() => void q.refetch()}>{t('retry')}</Button>
      </section>
    );
  } else {
    const d = q.data;
    const empty = d.recent_transactions.length === 0;
    body = (
      <>
        {empty ? (
          <section className="grid justify-items-center gap-2 rounded-md border border-border bg-surface p-8 text-center shadow-1">
            <h2 className="text-heading text-text">{t('emptyTitle')}</h2>
            <p className="max-w-sm text-body text-text-muted">{t('emptyLead')}</p>
          </section>
        ) : null}
        <div className="grid items-start gap-4 md:grid-cols-2">
          <WeekCard week={d.current_week} />
          <PaceCard d={d} householdId={householdId} isOwner={isOwner} />
          <SavingsCard d={d} householdId={householdId} />
        </div>
        {empty ? null : (
          <div className="grid items-start gap-4 md:grid-cols-2">
            <Recent d={d} householdId={householdId} />
            <div className="grid gap-4">
              <WeekChange d={d} />
              <Categories d={d} />
            </div>
          </div>
        )}
      </>
    );
  }

  return (
    <>
      <div className="grid gap-1">
        <h1 className="text-title text-text">{t('title')}</h1>
        <p className="text-body-sm text-text-muted">{q.data ? `${householdName} · ${formatDate(q.data.as_of)}` : householdName}</p>
      </div>
      {body}
    </>
  );
}

function Figure({ label, value, align, tone }: { label: string; value: string; align?: 'right'; tone?: 'danger' }) {
  return (
    <div className={cn('grid', align === 'right' && 'text-right')}>
      <span className="text-caption text-text-muted">{label}</span>
      <strong className={cn('text-label', tone === 'danger' ? 'text-danger-text' : 'text-text')}>{value}</strong>
    </div>
  );
}

/** Week card (UX spec §3.1 item 1; budget engine §5). */
function WeekCard({ week }: { week: Week }) {
  const t = useTranslations('reporting.week');
  const title = (
    <h2 id="week-title" className="text-heading text-text">
      {t('title')} <span className="text-body-sm font-normal text-text-muted">({formatWeek(week.week_start, week.week_end)})</span>
    </h2>
  );
  if (week.target_amount === null) {
    return (
      <section className={card} aria-labelledby="week-title">
        {title}
        <div className="grid">
          <span className="text-caption text-text-muted">{t('spent')}</span>
          <strong className="text-title text-text" aria-label={t('spentLabel')}>{formatIDR(week.actual_amount)}</strong>
        </div>
        <Notice tone="info">{t('noTarget')}</Notice>
      </section>
    );
  }
  const target = week.target_amount;
  const over = week.over_target;
  const pct = target > 0 ? Math.min(100, Math.round((week.actual_amount * 100) / target)) : 100;
  return (
    <section className={card} aria-labelledby="week-title">
      <div className="flex flex-wrap items-start justify-between gap-2">
        {title}
        <span className={cn('rounded-full px-2 py-0.5 text-caption font-semibold', over ? 'bg-warning-soft text-warning-text' : 'bg-primary-soft text-primary-text')}>
          {over ? t('overBadge') : t('onTrackBadge')}
        </span>
      </div>
      <div className="grid">
        <span className="text-caption text-text-muted">{over ? t('overLabel') : t('remainingLabel')}</span>
        <strong className={cn('text-title', over ? 'text-warning-text' : 'text-text')} aria-label={over ? t('overLabel') : t('remainingLabel')}>
          {formatIDR(over ? Math.abs(week.difference ?? 0) : (week.remaining_target ?? 0))}
        </strong>
      </div>
      <div className="h-2 overflow-hidden rounded-full bg-surface-muted" role="progressbar" aria-label={t('progress')} aria-valuemin={0} aria-valuemax={100} aria-valuenow={pct}>
        <span className={cn('block h-full', over ? 'bg-warning-mark' : 'bg-primary')} style={{ width: `${pct}%` }} />
      </div>
      <div className="flex justify-between gap-2">
        <Figure label={t('actual')} value={formatIDR(week.actual_amount)} />
        <Figure label={t('target')} value={formatIDR(target)} align="right" />
      </div>
      {week.has_untracked_segments ? <p className="text-caption text-text-muted">{t('partial')}</p> : null}
    </section>
  );
}

/** Pace card (UX spec §3.1 item 2; SRS-RPT-008). */
function PaceCard({ d, householdId, isOwner }: { d: Dashboard; householdId: string; isOwner: boolean }) {
  const t = useTranslations('reporting.pace');
  const budgetHref = `/h/${householdId}/budgets/${d.period}`;
  const budget = d.month.budget_amount;
  const p = d.pace;
  let insight: ReactNode;
  let footer: ReactNode;
  if (budget === null || p.difference === null) {
    insight = (
      <p className="text-body text-text">
        <strong className="text-title" aria-label={t('spentLabel')}>{formatIDR(p.actual_to_date)}</strong> <span className="text-body-sm text-text-muted">{t('spentThisMonth')}</span>
      </p>
    );
    footer = isOwner ? (
      <div className="grid gap-2">
        <Notice tone="info">{t('noBudgetOwner')}</Notice>
        <Link href={budgetHref} className="inline-flex h-10 items-center justify-center rounded-sm bg-primary px-4 text-label text-on-primary hover:opacity-90">{t('setBudget')}</Link>
      </div>
    ) : (
      <Notice tone="info">{t('noBudgetMember')}</Notice>
    );
  } else {
    const verdict = paceVerdict(p.difference);
    const remaining = d.month.remaining_amount ?? 0;
    insight = (
      <div className="grid gap-1">
        <p className={cn('flex items-center gap-2 text-heading', verdict === 'above' ? 'text-warning-text' : 'text-primary-text')} aria-label={t('verdictLabel')}>
          <span aria-hidden="true">{verdict === 'above' ? '▲' : verdict === 'below' ? '▼' : '●'}</span>
          {t(`verdict.${verdict}`, { amount: formatIDR(Math.abs(p.difference)) })}
        </p>
        <p className="text-body-sm text-text-muted">
          {t(verdict === 'above' ? 'contextAbove' : 'contextBelow', {
            used: d.month.utilization_percent === null ? '—' : formatPercent(d.month.utilization_percent),
            month: monthProgress(p.days_elapsed, p.days_in_month),
            elapsed: p.days_elapsed,
            days: p.days_in_month,
          })}
        </p>
      </div>
    );
    footer = (
      <div className="flex justify-between gap-2">
        <Figure label={d.month.over_budget ? t('overBudget') : t('remaining')} value={formatIDR(remaining)} tone={d.month.over_budget ? 'danger' : undefined} />
        <Figure label={t('budget')} value={formatIDR(budget)} align="right" />
      </div>
    );
  }
  return (
    <section className={card} aria-labelledby="pace-title">
      <div className="flex items-center justify-between gap-2">
        <h2 id="pace-title" className="text-heading text-text">{t('title', { month: isMonthKey(d.period) ? formatMonthName(d.period) : formatRange(d.period_start, d.period_end) })}</h2>
        {budget !== null ? <Link href={budgetHref} className="text-body-sm font-semibold text-primary-text hover:underline">{t('detail')}</Link> : null}
      </div>
      {insight}
      <PaceChart pace={p} budget={budget} />
      {footer}
    </section>
  );
}

/**
 * Pemasukan & sisa (UX spec MVP 3 §3.1; SRS-INC-006, US-041): the server's income,
 * spending, net and savings rate of the period. Without income, sisa is "—" and the rate
 * is not shown (AC-041-3), with "Catat pemasukan".
 */
function SavingsCard({ d, householdId }: { d: Dashboard; householdId: string }) {
  const t = useTranslations('reporting.savings');
  const s = d.savings;
  const none = s.income_amount === 0 || s.savings_rate_percent === null;
  const row = (label: string, value: ReactNode) => (
    <div className="flex items-baseline justify-between gap-2">
      <dt className="text-body-sm text-text-muted">{label}</dt>
      <dd className="text-label tabular-nums text-text">{value}</dd>
    </div>
  );
  return (
    <section className={card} aria-labelledby="savings-title">
      <div className="flex items-center justify-between gap-2">
        <h2 id="savings-title" className="text-heading text-text">{t('title')}</h2>
        {none ? null : <Link href={`/h/${householdId}/transactions?type=income`} className="text-body-sm font-semibold text-primary-text hover:underline">{t('view')}</Link>}
      </div>
      {none ? (
        <>
          <dl className="grid gap-1" aria-label={t('title')}>
            {row(t('spending'), formatIDR(s.spending_amount))}
            {row(t('net'), '—')}
          </dl>
          <p className="text-body-sm text-text-muted">{t('empty')}</p>
          <Button className="w-fit" size="sm" variant="secondary" onClick={openIncomeEntry}>
            <Icon name="plus" />
            {t('record')}
          </Button>
        </>
      ) : (
        <dl className="grid gap-1" aria-label={t('title')}>
          {row(t('income'), <span className="text-income-text">+{formatIDR(s.income_amount)}</span>)}
          {row(t('spending'), formatIDR(s.spending_amount))}
          {row(t('net'), <strong className={cn('text-heading', s.net_amount < 0 && 'text-danger-text')}>{formatIDR(s.net_amount)}</strong>)}
          {row(t('rate'), `${formatPercent(s.savings_rate_percent as number)}%`)}
        </dl>
      )}
    </section>
  );
}

/** Latest 5 transactions (UX spec §3.1 item 3). */
function Recent({ d, householdId }: { d: Dashboard; householdId: string }) {
  const t = useTranslations('reporting.recent');
  return (
    <section className="grid gap-2 rounded-md border border-border bg-surface shadow-1" aria-labelledby="recent-title">
      <div className="flex items-center justify-between gap-2 px-4 pt-4 sm:px-6">
        <h2 id="recent-title" className="text-heading text-text">{t('title')}</h2>
        <Link href={`/h/${householdId}/transactions`} className="text-body-sm font-semibold text-primary-text hover:underline">{t('all')}</Link>
      </div>
      <ul className="divide-y divide-border pb-2">
        {d.recent_transactions.map((r) => (
          <li key={r.id}>
            <Link href={`/h/${householdId}/transactions/${r.id}`} className="flex items-center gap-3 px-4 py-3 hover:bg-surface-muted sm:px-6">
              <CategoryIcon icon={r.category.icon} color={r.category.color} />
              <span className="grid min-w-0 grow">
                <span className="truncate text-label text-text">{r.title}</span>
                <span className="truncate text-caption text-text-muted">
                  {[r.category.name, r.item_count > 1 ? t('items', { count: r.item_count }) : null, formatDay(r.transaction_date)].filter(Boolean).join(' · ')}
                </span>
              </span>
              <span className="text-label tabular-nums text-text">{formatIDR(r.total_amount)}</span>
            </Link>
          </li>
        ))}
      </ul>
    </section>
  );
}

/** Week over week (UX spec §3.1 item 4; SRS-RPT-004). Direction in words, not color only. */
function WeekChange({ d }: { d: Dashboard }) {
  const t = useTranslations('reporting.change');
  const c = d.week_change;
  let line: ReactNode;
  if (c.percent === null) {
    line = <p className="text-body text-text-muted">{t('noPrevious')}</p>;
  } else if (c.amount === 0) {
    line = <p className="text-body text-text">{t('same')}</p>;
  } else {
    const up = c.amount > 0;
    line = (
      <p className={cn('grid', up ? 'text-warning-text' : 'text-primary-text')} aria-label={t('label')}>
        <span className="text-heading">
          <span aria-hidden="true">{up ? '↑ ' : '↓ '}</span>
          {formatIDR(Math.abs(c.amount))} ({up ? '+' : ''}{formatPercent(c.percent)}%)
        </span>
        <span className="text-caption">{up ? t('more') : t('less')}</span>
      </p>
    );
  }
  return (
    <section className={card} aria-labelledby="change-title">
      <h2 id="change-title" className="text-heading text-text">{t('title')}</h2>
      {line}
      <p className="text-caption text-text-muted">{t('figures', { current: formatIDR(d.current_week.actual_amount), previous: formatIDR(d.previous_week_actual) })}</p>
    </section>
  );
}

/** This month's categories, largest first (UX spec §3.1 item 5; SRS-RPT-005). */
function Categories({ d }: { d: Dashboard }) {
  const t = useTranslations('reporting.categories');
  return (
    <section className={card} aria-labelledby="cats-title">
      <h2 id="cats-title" className="text-heading text-text">{t('title')}</h2>
      <CategoryBars rows={d.category_breakdown.slice(0, 5)} empty={t('empty')} />
    </section>
  );
}
