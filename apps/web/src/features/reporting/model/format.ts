// Display helpers for the reports (UX spec §6). Every figure comes from the server; these
// only format it. Dates are calendar dates, formatted in UTC so nothing shifts a day.

const utc = (d: string) => new Date(`${d}T00:00:00Z`);
const dayMonth = new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short', timeZone: 'UTC' });
const fullDate = new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' });
const monthName = new Intl.DateTimeFormat('id-ID', { month: 'long', timeZone: 'UTC' });
const oneDecimal = new Intl.NumberFormat('id-ID', { minimumFractionDigits: 1, maximumFractionDigits: 1 });
const compact = new Intl.NumberFormat('id-ID', { maximumFractionDigits: 1 });

/** 85 → "85,0"; −10 → "−10,0" (a server percent with one decimal; UX spec §6 `85,0%`). */
export function formatPercent(p: number): string {
  const s = oneDecimal.format(Math.abs(p));
  return p < 0 ? `−${s}` : s;
}

/** "24–30 Nov"; "30 Nov – 6 Des" across months; "30 Nov" for one day. */
export function formatWeek(start: string, end: string): string {
  if (start === end) return dayMonth.format(utc(start));
  const [da, ma] = dayMonth.format(utc(start)).split(' ');
  const [db, mb] = dayMonth.format(utc(end)).split(' ');
  return ma === mb ? `${da}–${db} ${mb}` : `${da} ${ma} – ${db} ${mb}`;
}

/** "24 Nov 2026" */
export const formatDate = (d: string) => fullDate.format(utc(d));

/** "18 Nov" */
export const formatDay = (d: string) => dayMonth.format(utc(d));

const monthYear = new Intl.DateTimeFormat('id-ID', { month: 'long', year: 'numeric', timeZone: 'UTC' });

/** "2026-11" → "November 2026" */
export const formatPeriod = (period: string) => monthYear.format(utc(`${period}-01`));

/** "2026-11" + n months. */
export function addPeriod(period: string, n: number): string {
  const [y = 0, m = 1] = period.split('-').map(Number);
  const d = new Date(Date.UTC(y, m - 1 + n, 1));
  return `${d.getUTCFullYear()}-${String(d.getUTCMonth() + 1).padStart(2, '0')}`;
}

/** "2026-11" → "November" */
export const formatMonthName = (period: string) => monthName.format(utc(`${period}-01`));

/** Chart labels (UX spec §6): 1.700.000 → "Rp1,7 jt", 850.000 → "Rp850 rb", 900 → "Rp900". */
export function formatCompact(amount: number): string {
  const a = Math.abs(amount);
  const sign = amount < 0 ? '−' : '';
  if (a >= 1_000_000) return `${sign}Rp${compact.format(Math.floor(a / 100_000) / 10)} jt`;
  if (a >= 1_000) return `${sign}Rp${compact.format(Math.floor(a / 1_000))} rb`;
  return `${sign}Rp${a}`;
}

/** How far the month is, as a whole percent of its days (25 of 30 → 83). Not money. */
export const monthProgress = (daysElapsed: number, daysInMonth: number) => Math.round((daysElapsed * 100) / daysInMonth);

export type Verdict = 'above' | 'below' | 'on';

/** Pace verdict from the server's difference (actual − planned): positive is above the plan. */
export const paceVerdict = (difference: number): Verdict => (difference > 0 ? 'above' : difference < 0 ? 'below' : 'on');
