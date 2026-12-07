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

// ── Budget periods (MVP 3, ADR-0031, BR-032) ───────────────────────────────

/** A period key in the API's month form ("2026-11") rather than a start date. */
export const isMonthKey = (key: string) => /^\d{4}-\d{2}$/.test(key);

/** The start date of a period key: "2026-11" → "2026-11-01". */
export const keyStart = (key: string) => (isMonthKey(key) ? `${key}-01` : key);

/** "2026-11-25" + n days. */
export function addDays(date: string, n: number): string {
  const d = utc(date);
  d.setUTCDate(d.getUTCDate() + n);
  return d.toISOString().slice(0, 10);
}

/** "25 Nov – 24 Des 2026", "1–24 Jan 2027", "25 Des 2026 – 24 Jan 2027". */
export function formatRange(start: string, end: string): string {
  const ys = start.slice(0, 4);
  const ye = end.slice(0, 4);
  if (ys !== ye) return `${dayMonth.format(utc(start))} ${ys} – ${dayMonth.format(utc(end))} ${ye}`;
  return `${formatSegment(start, end)} ${ye}`;
}

/** BR-032 rule 2: the month name for a calendar month, otherwise the range. */
export function formatPeriodLabel(p: { period: string; start: string; end: string }): string {
  return isMonthKey(p.period) ? formatPeriod(p.period) : formatRange(p.start, p.end);
}

/**
 * BR-033 rule 3 preview (the server's GET /budget-period gives the same): last budget ×
 * days ÷ 30, rounded half up to Rp1.000. Integers only.
 */
export function suggestedBudget(last: number, days: number): number {
  return Math.floor((2 * last * days + 30_000) / 60_000) * 1000;
}
