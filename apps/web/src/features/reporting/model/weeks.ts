import type { ReportWeek } from '../api/weekly';
import { formatCompact } from './format';

// Week ranges and the bar chart of S-11 (UX spec §3, prototype weeklyChart). Pure.

/** Today ("YYYY-MM-DD") in a timezone. */
export function todayIn(timeZone: string, now = new Date()): string {
  return new Intl.DateTimeFormat('en-CA', { timeZone, year: 'numeric', month: '2-digit', day: '2-digit' }).format(now);
}

function addDays(date: string, n: number): string {
  const d = new Date(`${date}T00:00:00Z`);
  d.setUTCDate(d.getUTCDate() + n);
  return d.toISOString().slice(0, 10);
}

/** The `count` Monday–Sunday weeks ending with the week of `today`. */
export function lastWeeks(today: string, count: number): { from: string; to: string } {
  const dow = (new Date(`${today}T00:00:00Z`).getUTCDay() + 6) % 7; // Monday = 0
  const monday = addDays(today, -dow);
  return { from: addDays(monday, -7 * (count - 1)), to: addDays(monday, 6) };
}

export const CHART_W = 640;
export const CHART_H = 220;
const pad = { l: 56, r: 8, t: 8, b: 28 };

/** SVG coordinate with one decimal (pixels, not money). */
const c = (n: number) => Math.round(n * 10) / 10;

export interface Bar {
  week: ReportWeek;
  x: number; // column left
  width: number; // column width
  cx: number;
  barWidth: number;
  top: number | null; // y of the bar top; null when actual is 0
  targetY: number | null;
}

export interface WeeklyChart {
  bars: Bar[];
  baseY: number;
  ticks: { y: number; label: string }[];
}

/** Bars for actual spending with a target tick per week; the scale is a round step of Rp200 rb. */
export function weeklyChart(weeks: ReportWeek[]): WeeklyChart {
  const iw = CHART_W - pad.l - pad.r;
  const ih = CHART_H - pad.t - pad.b;
  const max = Math.max(1, ...weeks.map((w) => Math.max(w.actual_amount, w.target_amount ?? 0)));
  const nice = Math.ceil(max / 200_000) * 200_000;
  const y = (v: number) => c(pad.t + ih - (v / nice) * ih);
  const col = iw / Math.max(weeks.length, 1);
  const barWidth = c(Math.min(36, col * 0.5));
  return {
    baseY: y(0),
    ticks: [0, nice / 2, nice].map((v) => ({ y: y(v), label: formatCompact(v) })),
    bars: weeks.map((w, i) => ({
      week: w,
      x: c(pad.l + col * i),
      width: c(col),
      cx: c(pad.l + col * (i + 0.5)),
      barWidth,
      top: w.actual_amount > 0 ? y(w.actual_amount) : null,
      targetY: w.target_amount === null ? null : y(w.target_amount),
    })),
  };
}
