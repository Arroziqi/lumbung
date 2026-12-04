'use client';

import Link from 'next/link';
import { useTranslations } from 'next-intl';
import type { ReactNode } from 'react';
import { cn } from '@/shared/lib/cn';
import { formatIDR } from '@/shared/lib/money';
import { Button } from '@/shared/ui/button';
import { Notice } from '@/shared/ui/notice';
import { PriceChangeBadge, usePriceChangeText } from '@/shared/ui/price-change-badge';
import { ScrollRegion } from '@/shared/ui/scroll-region';
import { useMonthlyReport, type MonthlyReport } from '../api/monthly';
import { addPeriod, formatPercent, formatPeriod, formatWeek } from '../model/format';
import { todayIn } from '../model/weeks';
import { CategoryBars } from './category-bars';
import { ReportTabs } from './report-tabs';

const card = 'grid gap-3 rounded-md border border-border bg-surface p-4 shadow-1 sm:p-6';
const th = 'px-3 py-2 font-semibold';
const statusClass: Record<string, string> = {
  closed: 'bg-surface-muted text-text-muted',
  current: 'bg-primary-soft text-primary-text',
  planned: 'bg-info-soft text-info-text',
};

/**
 * S-12 Laporan bulanan (US-020, US-021; SRS-RPT-003, 005): the month's spending against
 * its budget, categories, the biggest items and the month's weeks with the targets the
 * budget held (frozen ones stay as they were). Every figure is the server's.
 */
export function MonthlyReportPage({ householdId, period, timeZone }: { householdId: string; period: string; timeZone: string }) {
  const t = useTranslations('reporting.monthly');
  const te = useTranslations('errors');
  const q = useMonthlyReport(householdId, period);
  const base = `/h/${householdId}/reports/monthly`;
  const current = todayIn(timeZone).slice(0, 7);

  let body: ReactNode;
  if (q.isPending) {
    body = (
      <div className="grid gap-4" aria-busy="true" aria-label={t('loading')}>
        <div className="h-28 animate-pulse rounded-md bg-surface-muted" />
        <div className="h-64 animate-pulse rounded-md bg-surface-muted" />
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
    body = <Report r={q.data} />;
  }

  return (
    <>
      <h1 className="text-title text-text">{t('title')}</h1>
      <ReportTabs householdId={householdId} active="monthly" period={current} />
      <nav aria-label={t('monthNav')} className="flex items-center justify-between rounded-md border border-border bg-surface px-2 py-1 shadow-1">
        <Link className="rounded-sm px-3 py-2 text-label text-primary-text hover:bg-surface-muted" href={`${base}/${addPeriod(period, -1)}`} aria-label={t('prevMonth')}>‹</Link>
        <h2 className="text-label text-text">{formatPeriod(period)}</h2>
        <Link className="rounded-sm px-3 py-2 text-label text-primary-text hover:bg-surface-muted" href={`${base}/${addPeriod(period, 1)}`} aria-label={t('nextMonth')}>›</Link>
      </nav>
      {body}
    </>
  );
}

function Report({ r }: { r: MonthlyReport }) {
  const t = useTranslations('reporting.monthly');
  const ts = useTranslations('budgeting.statuses');
  const over = r.remaining_amount !== null && r.remaining_amount < 0;
  return (
    <>
      <section className={cn(card, 'sm:grid-cols-2')} aria-label={t('summary')}>
        <div className="grid content-start">
          <span className="text-caption text-text-muted">{t('spent')}</span>
          <strong className="text-title text-text" aria-label={t('spent')}>{formatIDR(r.actual_amount)}</strong>
        </div>
        <div className="grid content-start">
          {r.budget_amount === null ? (
            <>
              <span className="text-caption text-text-muted">{t('budget')}</span>
              <strong className="text-heading text-text-muted">{t('noBudget')}</strong>
            </>
          ) : (
            <>
              <span className="text-caption text-text-muted">{over ? t('overBudget') : t('remaining')}</span>
              <strong className={cn('text-title', over ? 'text-danger-text' : 'text-text')} aria-label={over ? t('overBudget') : t('remaining')}>{formatIDR(r.remaining_amount)}</strong>
              <span className="text-caption text-text-muted">
                {t('of', { budget: formatIDR(r.budget_amount), used: r.utilization_percent === null ? '—' : formatPercent(r.utilization_percent) })}
              </span>
            </>
          )}
        </div>
      </section>
      <div className="grid items-start gap-4 md:grid-cols-2">
        <section className={card} aria-labelledby="m-cats">
          <h2 id="m-cats" className="text-heading text-text">{t('categories')}</h2>
          <CategoryBars rows={r.category_breakdown} empty={t('noSpending')} />
        </section>
        <section className={card} aria-labelledby="m-items">
          <h2 id="m-items" className="text-heading text-text">{t('topItems')}</h2>
          {r.top_items.length === 0 ? (
            <p className="text-body-sm text-text-muted">{t('noSpending')}</p>
          ) : (
            <ScrollRegion aria-label={t('scrollItems')} className="rounded-md border border-border">
              <table className="w-full text-body-sm tabular-nums">
                <thead className="bg-primary-soft text-left text-caption text-primary-text">
                  <tr><th className={th}>{t('item')}</th><th className={cn(th, 'text-right')}>{t('times')}</th><th className={cn(th, 'text-right')}>{t('total')}</th></tr>
                </thead>
                <tbody>
                  {r.top_items.map((it) => (
                    <tr key={it.name} className="border-t border-border even:bg-surface-muted/50">
                      <td className="px-3 py-2 text-text">{it.name}</td>
                      <td className="px-3 py-2 text-right">{t('timesValue', { count: it.times_bought })}</td>
                      <td className="px-3 py-2 text-right">{formatIDR(it.amount)}</td>
                    </tr>
                  ))}
                </tbody>
              </table>
            </ScrollRegion>
          )}
        </section>
      </div>
      <section className={card} aria-labelledby="m-weeks">
        <h2 id="m-weeks" className="text-heading text-text">{t('weeks')}</h2>
        <ScrollRegion aria-label={t('scrollWeeks')} className="rounded-md border border-border">
          <table className="w-full min-w-[420px] text-body-sm tabular-nums">
            <thead className="bg-primary-soft text-left text-caption text-primary-text">
              <tr><th className={th}>{t('week')}</th><th className={cn(th, 'text-right')}>{t('target')}</th><th className={cn(th, 'text-right')}>{t('actual')}</th><th className={th}>{t('status')}</th></tr>
            </thead>
            <tbody>
              {r.weeks.map((w) => (
                <tr key={w.week_start} className={cn('border-t border-border even:bg-surface-muted/50', w.status === 'current' && 'border-l-[3px] border-l-primary bg-primary-soft/40')}>
                  <td className="px-3 py-2 text-text">{formatWeek(w.week_start, w.week_end)}</td>
                  <td className="px-3 py-2 text-right">{w.target_amount === null ? <span className="whitespace-nowrap text-text-muted">{t('untracked')}</span> : formatIDR(w.target_amount)}</td>
                  <td className="px-3 py-2 text-right">
                    {w.status === 'planned' ? <span className="text-text-muted">—</span> : formatIDR(w.actual_amount)}
                    {w.over_target ? <span className="block text-caption font-semibold text-warning-text">{t('overTarget')}</span> : null}
                  </td>
                  <td className="px-3 py-2"><span className={cn('rounded-full px-2 py-0.5 text-caption font-semibold', statusClass[w.status])}>{ts(w.status)}</span></td>
                </tr>
              ))}
            </tbody>
          </table>
        </ScrollRegion>
      </section>
      <PriceChanges rows={r.price_changes} />
    </>
  );
}

/**
 * S-12 "Harga berubah bulan ini" (SRS-PRC-004, BR-031 rule 5; UX spec MVP 2 §3.5): three
 * columns so it fits 390 px — Barang with "per unit", Harga "old → new", Selisih with the
 * badge. Rows come ordered from the server (rises first).
 */
function PriceChanges({ rows }: { rows: MonthlyReport['price_changes'] }) {
  const t = useTranslations('reporting.monthly');
  const changeText = usePriceChangeText();
  return (
    <section className={card} aria-labelledby="m-prices">
      <h2 id="m-prices" className="text-heading text-text">{t('prices')}</h2>
      {rows.length === 0 ? (
        <p className="text-body-sm text-text-muted">{t('noPriceChanges')}</p>
      ) : (
        <ScrollRegion aria-label={t('scrollPrices')} className="rounded-md border border-border">
          <table className="w-full text-body-sm tabular-nums">
            <thead className="bg-primary-soft text-left text-caption text-primary-text">
              <tr><th className={th}>{t('item')}</th><th className={th}>{t('price')}</th><th className={cn(th, 'text-right')}>{t('change')}</th></tr>
            </thead>
            <tbody>
              {rows.map((c) => (
                <tr key={`${c.name}/${c.unit}`} className="border-t border-border even:bg-surface-muted/50">
                  <td className="px-3 py-2 text-text">
                    <span className="block">{c.name}</span>
                    <span className="block text-caption text-text-muted">{t('perUnit', { unit: c.unit })}</span>
                  </td>
                  <td className="px-3 py-2 text-text">{formatIDR(c.previous_unit_price)} → {formatIDR(c.current_unit_price)}</td>
                  <td className="px-3 py-2 text-right">
                    <span className="inline-flex items-center justify-end gap-2">
                      <span>{c.change > 0 ? '+' : '−'}{formatIDR(Math.abs(c.change))}</span>
                      <PriceChangeBadge change={c.change} detail={changeText(c, c.name)} />
                    </span>
                  </td>
                </tr>
              ))}
            </tbody>
          </table>
        </ScrollRegion>
      )}
    </section>
  );
}
