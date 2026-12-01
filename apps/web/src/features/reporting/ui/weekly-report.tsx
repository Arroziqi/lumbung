'use client';

import { useTranslations } from 'next-intl';
import { useEffect, useRef, type ReactNode } from 'react';
import { cn } from '@/shared/lib/cn';
import { formatIDR } from '@/shared/lib/money';
import { Button } from '@/shared/ui/button';
import { Notice } from '@/shared/ui/notice';
import { ScrollRegion } from '@/shared/ui/scroll-region';
import { useWeeklyReport, type ReportWeek } from '../api/weekly';
import { formatPercent, formatWeek } from '../model/format';
import { CHART_H, CHART_W, lastWeeks, todayIn, weeklyChart } from '../model/weeks';
import { ReportTabs } from './report-tabs';

const WEEKS = 8; // prototype S-11: the 8 weeks ending with the current week
const card = 'grid gap-3 rounded-md border border-border bg-surface p-4 shadow-1 sm:p-6';
const statusClass: Record<string, string> = {
  closed: 'bg-surface-muted text-text-muted',
  current: 'bg-primary-soft text-primary-text',
  planned: 'bg-info-soft text-info-text',
};

/**
 * S-11 Laporan mingguan (US-019, SRS-RPT-002, 004): actual against target per week as a
 * bar chart, then a table, newest week first. Every figure is the server's.
 */
export function WeeklyReportPage({ householdId, timeZone }: { householdId: string; timeZone: string }) {
  const t = useTranslations('reporting.weekly');
  const te = useTranslations('errors');
  const { from, to } = lastWeeks(todayIn(timeZone), WEEKS);
  const q = useWeeklyReport(householdId, from, to);

  let body: ReactNode;
  if (q.isPending) {
    body = (
      <div className="grid gap-4" aria-busy="true" aria-label={t('loading')}>
        <div className="h-64 animate-pulse rounded-md bg-surface-muted" />
        <div className="h-72 animate-pulse rounded-md bg-surface-muted" />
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
    const r = q.data;
    const empty = r.total_actual === 0 && r.total_target === null;
    body = empty ? (
      <section className="grid justify-items-center gap-2 rounded-md border border-border bg-surface p-8 text-center shadow-1">
        <h2 className="text-heading text-text">{t('emptyTitle')}</h2>
        <p className="max-w-sm text-body text-text-muted">{t('emptyLead')}</p>
      </section>
    ) : (
      <>
        <section className={card} aria-labelledby="weekly-chart-title">
          <h2 id="weekly-chart-title" className="text-heading text-text">{t('chartTitle', { count: WEEKS })}</h2>
          <Chart weeks={r.weeks} />
        </section>
        <WeeksTable weeks={r.weeks} totalActual={r.total_actual} totalTarget={r.total_target} />
      </>
    );
  }

  return (
    <>
      <div className="grid gap-1">
        <h1 className="text-title text-text">{t('title')}</h1>
        <p className="text-body-sm text-text-muted">{t('subtitle', { range: formatWeek(from, to) })}</p>
      </div>
      <ReportTabs householdId={householdId} active="weekly" period={todayIn(timeZone).slice(0, 7)} />
      {body}
    </>
  );
}

function Chart({ weeks }: { weeks: ReportWeek[] }) {
  const t = useTranslations('reporting.weekly');
  const g = weeklyChart(weeks);
  const scroller = useRef<HTMLDivElement>(null);
  // On narrow screens the chart scrolls; open it on the newest weeks.
  useEffect(() => {
    const el = scroller.current;
    if (el) el.scrollLeft = el.scrollWidth;
  }, [weeks]);
  return (
    <figure className="grid gap-2">
      <figcaption className="flex flex-wrap gap-x-4 gap-y-1 text-caption text-text-muted">
        <span className="flex items-center gap-1.5"><i className="inline-block size-3 rounded-sm bg-chart-actual" aria-hidden="true" />{t('legendActual')}</span>
        <span className="flex items-center gap-1.5"><i className="inline-block size-3 rounded-sm bg-warning-mark" aria-hidden="true" />{t('legendOver')}</span>
        <span className="flex items-center gap-1.5"><i className="inline-block h-0.5 w-4 bg-chart-target" aria-hidden="true" />{t('legendTarget')}</span>
      </figcaption>
      <ScrollRegion ref={scroller} aria-label={t('scrollChart')}>
        <svg viewBox={`0 0 ${CHART_W} ${CHART_H}`} className="min-w-[480px] w-full" role="img" aria-label={t('chartLabel')}>
          {g.ticks.map((tk) => (
            <g key={tk.label}>
              <line x1={56} x2={CHART_W - 8} y1={tk.y} y2={tk.y} className="stroke-border" strokeWidth={1} />
              <text x={48} y={tk.y + 4} textAnchor="end" className="fill-text-muted text-[11px]">{tk.label}</text>
            </g>
          ))}
          {g.bars.map((b) => (
            <g key={b.week.week_start}>
              {b.top !== null ? (
                <rect x={b.cx - b.barWidth / 2} y={b.top} width={b.barWidth} height={g.baseY - b.top} rx={4} className={b.week.over_target ? 'fill-warning-mark' : 'fill-chart-actual'} />
              ) : null}
              {b.targetY !== null ? <line x1={b.cx - b.barWidth / 2 - 6} x2={b.cx + b.barWidth / 2 + 6} y1={b.targetY} y2={b.targetY} className="stroke-chart-target" strokeWidth={2} /> : null}
              <text x={b.cx} y={CHART_H - 8} textAnchor="middle" className="fill-text-muted text-[11px]">{formatWeek(b.week.week_start, b.week.week_end).replace(/ \S+$/, '')}</text>
              <rect x={b.x} y={0} width={b.width} height={CHART_H} fill="transparent">
                <title>
                  {[formatWeek(b.week.week_start, b.week.week_end), t('tipActual', { amount: formatIDR(b.week.actual_amount) }), t('tipTarget', { amount: b.week.target_amount === null ? '—' : formatIDR(b.week.target_amount) }), b.week.over_target ? t('overTarget') : null]
                    .filter(Boolean)
                    .join(' · ')}
                </title>
              </rect>
            </g>
          ))}
        </svg>
      </ScrollRegion>
    </figure>
  );
}

function WeeksTable({ weeks, totalActual, totalTarget }: { weeks: ReportWeek[]; totalActual: number; totalTarget: number | null }) {
  const t = useTranslations('reporting.weekly');
  const ts = useTranslations('budgeting.statuses');
  const th = 'px-3 py-2 font-semibold';
  return (
    <section className={card} aria-labelledby="weekly-table-title">
      <h2 id="weekly-table-title" className="text-heading text-text">{t('tableTitle')}</h2>
      <ScrollRegion aria-label={t('scrollTable')} className="rounded-md border border-border">
        <table className="w-full min-w-[560px] text-body-sm">
          <thead className="bg-primary-soft text-left text-caption text-primary-text">
            <tr>
              <th className={th}>{t('week')}</th>
              <th className={cn(th, 'text-right')}>{t('target')}</th>
              <th className={cn(th, 'text-right')}>{t('actual')}</th>
              <th className={cn(th, 'text-right')}>{t('difference')}</th>
              <th className={cn(th, 'text-right')}>{t('change')}</th>
            </tr>
          </thead>
          <tbody>
            {weeks.slice().reverse().map((w) => {
              const c = w.change_vs_previous;
              return (
                <tr key={w.week_start} className={cn('border-t border-border tabular-nums even:bg-surface-muted/50', w.status === 'current' && 'border-l-[3px] border-l-primary bg-primary-soft/40')}>
                  <td className="px-3 py-2">
                    <span className="block text-text">{formatWeek(w.week_start, w.week_end)}</span>
                    <span className={cn('mt-1 inline-block rounded-full px-2 py-0.5 text-caption font-semibold', statusClass[w.status])}>{ts(w.status)}</span>
                    {w.over_target ? <span className="ml-1 mt-1 inline-block rounded-full bg-warning-soft px-2 py-0.5 text-caption font-semibold text-warning-text">{t('overTarget')}</span> : null}
                  </td>
                  <td className="px-3 py-2 text-right">
                    {w.target_amount === null ? <span className="whitespace-nowrap text-text-muted">{t('untracked')}</span> : formatIDR(w.target_amount)}
                    {w.target_amount !== null && w.has_untracked_segments ? <span className="block text-caption text-text-muted">{t('partial')}</span> : null}
                  </td>
                  <td className="px-3 py-2 text-right">{formatIDR(w.actual_amount)}</td>
                  <td className={cn('px-3 py-2 text-right', (w.difference ?? 0) < 0 && 'font-semibold text-warning-text')}>{formatIDR(w.difference)}</td>
                  <td className="px-3 py-2 text-right">
                    {c.percent === null ? <span className="text-text-muted" title={t('noPrevious')}>—</span> : (
                      <>
                        <span className="block">{c.amount > 0 ? '+' : ''}{formatIDR(c.amount)}</span>
                        <span className="block text-caption text-text-muted">({c.percent > 0 ? '+' : ''}{formatPercent(c.percent)}%)</span>
                      </>
                    )}
                  </td>
                </tr>
              );
            })}
          </tbody>
          <tfoot className="bg-primary-soft font-semibold text-primary-text tabular-nums">
            <tr className="border-t border-border">
              <td className="px-3 py-2">{t('total')}</td>
              <td className="px-3 py-2 text-right" aria-label={t('totalTarget')}>{totalTarget === null ? '—' : formatIDR(totalTarget)}</td>
              <td className="px-3 py-2 text-right" aria-label={t('totalActual')}>{formatIDR(totalActual)}</td>
              <td colSpan={2} />
            </tr>
          </tfoot>
        </table>
      </ScrollRegion>
      <p className="text-caption text-text-muted">{t('note')}</p>
    </section>
  );
}
