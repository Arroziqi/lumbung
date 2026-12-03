/**
 * Money helpers (ADR-0004). Amounts are integer IDR; never floats, never toFixed.
 * Mirrors the prototype rules (design/prototype/js/lib.js) and SRS BR-002.
 */
const idr = new Intl.NumberFormat('id-ID', { maximumFractionDigits: 0 });

/** formatIDR(24000) → "Rp24.000"; negative → "−Rp100.000"; null → "—". */
export function formatIDR(amount: number | null | undefined): string {
  if (amount === null || amount === undefined) return '—';
  const s = 'Rp' + idr.format(Math.abs(amount));
  return amount < 0 ? '−' + s : s;
}

/**
 * parseIDR accepts 24000, 24.000, Rp24.000, 24k, 24rb, 1,5jt, 1.5jt and returns an
 * integer, or null when the input is not a valid amount.
 */
export function parseIDR(input: string | null | undefined): number | null {
  if (input === null || input === undefined) return null;
  const s = String(input).trim().toLowerCase().replace(/^rp\.?\s*/, '').replace(/\s+/g, '');
  if (!s) return null;
  const m = /^([\d.,]+)(k|rb|ribu|jt|juta)?$/.exec(s);
  if (!m) return null;
  const num = m[1] ?? '';
  const suffix = m[2];
  if (suffix) {
    const mult = suffix === 'jt' || suffix === 'juta' ? 1_000_000 : 1_000;
    if ((num.match(/[.,]/g) ?? []).length > 1) return null;
    const [ip = '', fp = ''] = num.replace(',', '.').split('.');
    if (!/^\d+$/.test(ip) || (fp !== '' && !/^\d+$/.test(fp))) return null;
    const frac = fp ? Math.round((Number(fp) * mult) / 10 ** fp.length) : 0;
    return Number(ip) * mult + frac;
  }
  if (/^\d{1,3}([.,]\d{3})+$/.test(num)) return Number(num.replace(/[.,]/g, ''));
  if (/^\d+$/.test(num)) return Number(num);
  return null;
}

/**
 * Compact absolute amount for badges (BR-031 rule 3): 500 → "500", 2000 → "2k",
 * 1500 → "1,5k", 1200000 → "1,2jt". Integer arithmetic: tenths of the unit, half up.
 */
export function compactIDR(amount: number): string {
  const n = Math.abs(Math.trunc(amount));
  if (n < 1000) return String(n);
  const [unit, suffix] = n < 1_000_000 ? [1000, 'k'] : [1_000_000, 'jt'];
  const tenths = Math.floor((n * 10 + unit / 2) / unit);
  const whole = Math.floor(tenths / 10);
  const dec = tenths % 10;
  return `${whole}${dec ? `,${dec}` : ''}${suffix}`;
}
