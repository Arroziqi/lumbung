'use client';

import { useTranslations } from 'next-intl';
import { formatIDR } from '@/shared/lib/money';
import type { MonthPace } from '../api/dashboard';
import { formatCompact, formatDate } from '../model/format';
import { PACE_H, PACE_W, paceGeometry } from '../model/pace-chart';

/**
 * The one insight chart of S-05 (UX spec §3.1): cumulative spending (solid line, light
 * area, end dot with a direct label) against the even pace (dashed), the budget as a
 * labeled hairline, a legend, and a tooltip per day. The figures are in the card text.
 */
export function PaceChart({ pace, budget }: { pace: MonthPace; budget: number | null }) {
  const t = useTranslations('reporting.pace');
  const g = paceGeometry(pace, budget);
  return (
    <figure className="grid gap-2">
      <figcaption className="flex flex-wrap gap-x-4 gap-y-1 text-caption text-text-muted">
        <span className="flex items-center gap-1.5"><i className="inline-block h-0.5 w-4 rounded-full bg-chart-actual" aria-hidden="true" />{t('legendActual')}</span>
        {budget !== null ? <span className="flex items-center gap-1.5"><i className="inline-block w-4 border-t-2 border-dashed border-chart-reference" aria-hidden="true" />{t('legendPlan')}</span> : null}
      </figcaption>
      <svg viewBox={`0 0 ${PACE_W} ${PACE_H}`} className="w-full" role="img" aria-label={t('chartLabel')}>
        <line x1={0} x2={PACE_W} y1={g.baseY} y2={g.baseY} className="stroke-border" strokeWidth={1} />
        {g.budgetY !== null && budget !== null ? (
          <>
            <line x1={0} x2={PACE_W} y1={g.budgetY} y2={g.budgetY} className="stroke-border" strokeWidth={1} />
            <text x={4} y={g.budgetY - 6} className="fill-text-muted text-[10px]">{t('budgetLine', { amount: formatCompact(budget) })}</text>
          </>
        ) : null}
        {g.planned ? <polyline points={g.planned} fill="none" className="stroke-chart-reference" strokeWidth={1.5} strokeDasharray="4 4" /> : null}
        {g.area ? <polygon points={g.area} className="fill-chart-actual" fillOpacity={0.12} /> : null}
        {g.actual ? <polyline points={g.actual} fill="none" className="stroke-chart-actual" strokeWidth={2.5} strokeLinejoin="round" strokeLinecap="round" /> : null}
        {g.end ? (
          <>
            <circle cx={g.end.x} cy={g.end.y} r={5} className="fill-chart-actual" />
            <text x={g.end.x - 8} y={g.end.y - 10} textAnchor="end" className="fill-text text-[11px] font-semibold">{formatCompact(g.end.value)}</text>
          </>
        ) : null}
        {g.ticks.map((tk) => (
          <text key={tk.day} x={tk.x} y={PACE_H - 6} textAnchor="middle" className="fill-text-muted text-[10px]">{tk.day}</text>
        ))}
        {g.columns.map((c) => (
          <rect key={c.date} x={c.x} y={0} width={c.width} height={PACE_H} fill="transparent">
            <title>
              {[formatDate(c.date), c.cumulative === null ? t('notYet') : t('tipActual', { amount: formatIDR(c.cumulative) }), c.planned === null ? null : t('tipPlan', { amount: formatIDR(c.planned) })]
                .filter(Boolean)
                .join(' · ')}
            </title>
          </rect>
        ))}
      </svg>
    </figure>
  );
}
