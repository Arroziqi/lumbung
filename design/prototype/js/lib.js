/* Prototype library: money, quantity, calendar, and budget engine.
 * Mirrors SRS BR-002, BR-005..BR-009 and docs/04-domain/budget-engine.md so the
 * prototype shows numbers that follow the real rules. Throwaway code (ADR-0014). */
(function (root) {
  'use strict';

  // ── Money (integer IDR) ────────────────────────────────────────────
  const idrFmt = new Intl.NumberFormat('id-ID', { maximumFractionDigits: 0 });
  function formatIDR(n) {
    if (n === null || n === undefined) return '—';
    const s = 'Rp' + idrFmt.format(Math.abs(n));
    return n < 0 ? '−' + s : s;
  }
  function formatCompact(n) {
    if (Math.abs(n) >= 1e6) return 'Rp' + (n / 1e6).toLocaleString('id-ID', { maximumFractionDigits: 1 }) + ' jt';
    if (Math.abs(n) >= 1e3) return 'Rp' + Math.round(n / 1e3).toLocaleString('id-ID') + ' rb';
    return 'Rp' + n;
  }
  /** parseIDR accepts 24000, 24.000, Rp24.000, 24k, 24rb, 1,5jt, 1.5jt. Returns int or null. */
  function parseIDR(input) {
    if (input === null || input === undefined) return null;
    let s = String(input).trim().toLowerCase().replace(/^rp\.?\s*/, '').replace(/\s+/g, '');
    if (!s) return null;
    const m = s.match(/^([\d.,]+)(k|rb|ribu|jt|juta)?$/);
    if (!m) return null;
    let num = m[1]; const suffix = m[2];
    let mult = 1;
    if (suffix === 'k' || suffix === 'rb' || suffix === 'ribu') mult = 1000;
    if (suffix === 'jt' || suffix === 'juta') mult = 1000000;
    if (suffix) {
      // decimal comma or dot allowed with a suffix: 1,5jt / 1.5jt
      if ((num.match(/[.,]/g) || []).length > 1) return null;
      num = num.replace(',', '.');
      const [ip, fp = ''] = num.split('.');
      if (!/^\d+$/.test(ip) || (fp && !/^\d+$/.test(fp))) return null;
      // integer math: ip*mult + fp*mult/10^len
      const frac = fp ? Math.round(Number(fp) * mult / Math.pow(10, fp.length)) : 0;
      return Number(ip) * mult + frac;
    }
    // without suffix: dots/commas are thousand separators in id-ID
    if (/^\d{1,3}([.,]\d{3})+$/.test(num)) return Number(num.replace(/[.,]/g, ''));
    if (/^\d+$/.test(num)) return Number(num);
    return null;
  }

  // ── Quantity (milli-units) ─────────────────────────────────────────
  /** parseQty("0,5") → 500 milli; null if invalid (> 3 decimals, ≤ 0, > 1e6). */
  function parseQty(input) {
    const s = String(input ?? '').trim().replace(',', '.');
    if (!/^\d+(\.\d{1,3})?$/.test(s)) return null;
    const [ip, fp = ''] = s.split('.');
    const milli = Number(ip) * 1000 + Number((fp + '000').slice(0, 3));
    if (milli <= 0 || milli > 1e9) return null;
    return milli;
  }
  function formatQty(milli) {
    const v = milli / 1000;
    return v.toLocaleString('id-ID', { maximumFractionDigits: 3 });
  }

  // ── BR-002 item amounts ────────────────────────────────────────────
  function computeItem(qtyMilli, basis, price) {
    if (basis === 'unit') {
      return { unitPrice: price, subtotal: Math.floor((qtyMilli * price + 500) / 1000) };
    }
    return { unitPrice: Math.floor((price * 1000 * 2 + qtyMilli) / (2 * qtyMilli)), subtotal: price };
  }

  // ── Calendar (dates as 'YYYY-MM-DD' strings, UTC math) ─────────────
  const D = (s) => new Date(s + 'T00:00:00Z');
  const S = (d) => d.toISOString().slice(0, 10);
  const addDays = (s, n) => { const d = D(s); d.setUTCDate(d.getUTCDate() + n); return S(d); };
  const dayDiff = (a, b) => Math.round((D(b) - D(a)) / 86400000);
  const mondayOf = (s) => { const d = D(s); const wd = (d.getUTCDay() + 6) % 7; return addDays(s, -wd); };
  const periodOf = (s) => s.slice(0, 7);
  const periodFirst = (p) => p + '-01';
  const periodLast = (p) => { const [y, m] = p.split('-').map(Number); return S(new Date(Date.UTC(y, m, 0))); };
  const addPeriod = (p, n) => { const [y, m] = p.split('-').map(Number); const d = new Date(Date.UTC(y, m - 1 + n, 1)); return S(d).slice(0, 7); };

  const MONTHS = ['Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni', 'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember'];
  const MON = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des'];
  const DAYS = ['Minggu', 'Senin', 'Selasa', 'Rabu', 'Kamis', 'Jumat', 'Sabtu'];
  function fmtDate(s) { const d = D(s); return d.getUTCDate() + ' ' + MON[d.getUTCMonth()] + ' ' + d.getUTCFullYear(); }
  function fmtDay(s) { const d = D(s); return DAYS[d.getUTCDay()] + ', ' + d.getUTCDate() + ' ' + MON[d.getUTCMonth()]; }
  function fmtPeriod(p) { const [y, m] = p.split('-').map(Number); return MONTHS[m - 1] + ' ' + y; }
  function fmtRange(a, b) {
    const da = D(a), db = D(b);
    if (a === b) return da.getUTCDate() + ' ' + MON[da.getUTCMonth()];
    if (da.getUTCMonth() === db.getUTCMonth()) return da.getUTCDate() + '–' + db.getUTCDate() + ' ' + MON[db.getUTCMonth()];
    return da.getUTCDate() + ' ' + MON[da.getUTCMonth()] + ' – ' + db.getUTCDate() + ' ' + MON[db.getUTCMonth()];
  }

  // ── Budget engine (budget-engine.md) ───────────────────────────────
  function segments(period) {
    const first = periodFirst(period), last = periodLast(period);
    const out = []; let d = first;
    while (d <= last) {
      const ws = mondayOf(d);
      const e = addDays(ws, 6) < last ? addDays(ws, 6) : last;
      out.push({ period, weekStart: ws, start: d, end: e, days: dayDiff(d, e) + 1, target: null, status: 'planned' });
      d = addDays(e, 1);
    }
    return out;
  }
  function distribute(allocatable, segs) {
    if (!segs.length) return;
    if (allocatable <= 0) { segs.forEach((s) => (s.target = 0)); return; }
    const total = segs.reduce((a, s) => a + s.days, 0);
    const calc = segs.map((s, i) => ({ s, i, base: Math.floor((allocatable * s.days) / total), rem: (allocatable * s.days) % total }));
    let leftover = allocatable - calc.reduce((a, c) => a + c.base, 0);
    [...calc].sort((a, b) => b.rem - a.rem || a.i - b.i).slice(0, leftover).forEach((c) => c.base++);
    calc.forEach((c) => (c.s.target = c.base));
  }
  /**
   * Replays a budget's history: initial allocation at createdOn, then rollovers up to today.
   * actualFn(from, to) returns spending. Returns segments with targets and statuses.
   */
  function simulate(budget, today, actualFn) {
    const segs = segments(budget.period);
    const first = periodFirst(budget.period), last = periodLast(budget.period);
    const created = budget.createdOn;
    if (last < created) { segs.forEach((s) => { s.status = 'closed'; s.target = null; }); return segs; }
    if (first > created) {
      distribute(budget.amount, segs);
    } else {
      const cur = segs.find((s) => s.start <= created && created <= s.end);
      segs.forEach((s) => { if (s.end < cur.start) { s.target = null; s.untracked = true; } });
      distribute(budget.amount - actualFn(first, addDays(cur.start, -1)), segs.filter((s) => !s.untracked));
    }
    // rollovers (BR-008) for every tracked segment that has started by today
    segs.forEach((s, i) => {
      if (s.untracked || s.start > today || s.start <= created) return;
      distribute(budget.amount - actualFn(first, addDays(s.start, -1)), segs.slice(i));
    });
    segs.forEach((s) => { s.status = s.end < today ? 'closed' : s.start <= today ? 'current' : 'planned'; });
    return segs;
  }
  /** BR-007 preview: future targets if the budget amount changed today. */
  function previewChange(segs, newAmount, today, actualFn) {
    const copy = segs.map((s) => ({ ...s }));
    const cur = copy.find((s) => s.status === 'current');
    const planned = copy.filter((s) => s.status === 'planned');
    if (!copy.length) return copy;
    if (!cur) { if (planned.length === copy.length) distribute(newAmount, copy); return copy; }
    const first = periodFirst(cur.period);
    const reserve = Math.max(cur.target ?? 0, actualFn(cur.start, today));
    distribute(newAmount - actualFn(first, addDays(cur.start, -1)) - reserve, planned);
    return copy;
  }

  root.P = Object.assign(root.P || {}, {
    formatIDR, formatCompact, parseIDR, parseQty, formatQty, computeItem,
    addDays, dayDiff, mondayOf, periodOf, periodFirst, periodLast, addPeriod,
    fmtDate, fmtDay, fmtPeriod, fmtRange, MONTHS,
    segments, distribute, simulate, previewChange,
  });
  if (typeof module !== 'undefined') module.exports = root.P;
})(typeof window !== 'undefined' ? window : globalThis);
