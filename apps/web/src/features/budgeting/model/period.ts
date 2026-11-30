// Period helpers for S-10 (calendar months "YYYY-MM"; formatted in UTC so no shift).

const monthFmt = new Intl.DateTimeFormat('id-ID', { month: 'long', year: 'numeric', timeZone: 'UTC' });
const dayMonth = new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short', timeZone: 'UTC' });

const utc = (d: string) => new Date(`${d}T00:00:00Z`);

/** "2026-11" + n months. */
export function addPeriod(period: string, n: number): string {
  const [y = 0, m = 1] = period.split('-').map(Number);
  const d = new Date(Date.UTC(y, m - 1 + n, 1));
  return `${d.getUTCFullYear()}-${String(d.getUTCMonth() + 1).padStart(2, '0')}`;
}

/** "November 2026" */
export const formatPeriod = (period: string) => monthFmt.format(utc(`${period}-01`));

/** "2–8 Nov", or "30 Nov" for one day (UTC calendar dates). */
export function formatSegment(start: string, end: string): string {
  if (start === end) return dayMonth.format(utc(start));
  const a = dayMonth.format(utc(start));
  const b = dayMonth.format(utc(end));
  const [da, ma] = a.split(' ');
  const [db, mb] = b.split(' ');
  return ma === mb ? `${da}–${db} ${mb}` : `${a} – ${b}`;
}

/** The current period in a timezone. */
export function periodIn(timeZone: string, now = new Date()): string {
  return new Intl.DateTimeFormat('en-CA', { timeZone, year: 'numeric', month: '2-digit' }).format(now).slice(0, 7);
}

/** Utilization shown with one decimal, Indonesian style: 22.5 → "22,5". */
export const formatPercent = (p: number) => p.toLocaleString('id-ID', { minimumFractionDigits: 0, maximumFractionDigits: 1 });
