import type { MonthPace } from '../api/dashboard';

// Geometry of the pace chart (UX spec §3.1, prototype paceChart): cumulative spending as a
// solid line with an area, the even pace as a dashed line, the budget as a hairline. Pure,
// so it is unit-tested; the component only draws what this returns.

export const PACE_W = 360;
export const PACE_H = 170;
const pad = { l: 4, r: 14, t: 24, b: 20 };

/** SVG coordinate with one decimal (pixels, not money). */
const c = (n: number) => String(Math.round(n * 10) / 10);

export interface PaceGeometry {
  actual: string; // polyline points
  area: string; // polygon points
  planned: string | null;
  budgetY: number | null;
  end: { x: number; y: number; value: number } | null;
  baseY: number;
  ticks: { day: number; x: number }[];
  columns: { x: number; width: number; date: string; cumulative: number | null; planned: number | null }[];
}

export function paceGeometry(p: MonthPace, budget: number | null): PaceGeometry {
  const n = p.days_in_month;
  const iw = PACE_W - pad.l - pad.r;
  const ih = PACE_H - pad.t - pad.b;
  const top = Math.max(budget ?? 0, p.actual_to_date, 1) * 1.08;
  const x = (day: number) => pad.l + (n > 1 ? ((day - 1) / (n - 1)) * iw : iw / 2);
  const y = (v: number) => pad.t + ih - (v / top) * ih;
  const pt = (day: number, v: number) => `${c(x(day))},${c(y(v))}`;
  const actualPts = p.days.flatMap((d, i) => (d.cumulative_actual === null ? [] : [pt(i + 1, d.cumulative_actual)]));
  const plannedPts = p.days.flatMap((d, i) => (d.planned_cumulative === null ? [] : [pt(i + 1, d.planned_cumulative)]));
  const lastDay = p.days_elapsed;
  const step = iw / Math.max(n - 1, 1);
  return {
    actual: actualPts.join(' '),
    area: actualPts.length ? `${c(x(1))},${c(y(0))} ${actualPts.join(' ')} ${c(x(lastDay))},${c(y(0))}` : '',
    planned: plannedPts.length ? plannedPts.join(' ') : null,
    budgetY: budget === null ? null : y(budget),
    end: lastDay >= 1 ? { x: x(lastDay), y: y(p.actual_to_date), value: p.actual_to_date } : null,
    baseY: y(0),
    ticks: [1, 8, 15, 22, n].map((day) => ({ day, x: x(day) })),
    columns: p.days.map((d, i) => ({ x: x(i + 1) - step / 2, width: step, date: d.date, cumulative: d.cumulative_actual, planned: d.planned_cumulative })),
  };
}
