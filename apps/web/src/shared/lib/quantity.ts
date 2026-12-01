/** Quantity as integer milli-units (ADR-0004): "0,5" → 500. Max 3 decimals, > 0, ≤ 1,000,000. */
export function parseQty(input: string): number | null {
  const s = String(input ?? '').trim().replace(',', '.');
  if (!/^\d+(\.\d{1,3})?$/.test(s)) return null;
  const [ip = '0', fp = ''] = s.split('.');
  const milli = Number(ip) * 1000 + Number((fp + '000').slice(0, 3));
  return milli <= 0 || milli > 1_000_000_000 ? null : milli;
}

/** API form of a quantity: 500 → "0.5". */
export function qtyToApi(milli: number): string {
  const ip = Math.floor(milli / 1000);
  const frac = milli % 1000;
  return frac === 0 ? String(ip) : `${ip}.${String(1000 + frac).slice(1).replace(/0+$/, '')}`;
}

/**
 * Preview of BR-002 item amounts (the backend is authoritative):
 * unit basis → subtotal = round_half_up(q × price); total basis → unit = round_half_up(total ÷ q).
 * Integer arithmetic in BigInt, as the Go int64 code: q × price reaches 10^18, beyond
 * 2^53, while the results stay ≤ 10^15 and fit a number exactly (contracts/fixtures/amounts.json).
 */
export function computeItem(qtyMilli: number, basis: 'unit' | 'total', price: number) {
  const q = BigInt(qtyMilli);
  const p = BigInt(price);
  if (basis === 'unit') return { unitPrice: price, subtotal: Number((q * p + 500n) / 1000n) };
  return { unitPrice: Number((p * 2000n + q) / (2n * q)), subtotal: price };
}
