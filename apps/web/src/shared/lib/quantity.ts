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
 */
export function computeItem(qtyMilli: number, basis: 'unit' | 'total', price: number) {
  if (basis === 'unit') return { unitPrice: price, subtotal: Math.floor((qtyMilli * price + 500) / 1000) };
  return { unitPrice: Math.floor((price * 1000 * 2 + qtyMilli) / (2 * qtyMilli)), subtotal: price };
}
