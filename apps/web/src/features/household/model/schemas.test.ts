import { describe, expect, it } from 'vitest';
import { createHouseholdSchema, householdHome } from './schemas';

const issues = (v: unknown) => {
  const r = createHouseholdSchema.safeParse(v);
  const out: Record<string, string> = {};
  if (!r.success) for (const i of r.error.issues) out[String(i.path[0])] ??= i.message; // first issue per field, as the form shows
  return out;
};

describe('createHouseholdSchema (SRS-HH-001, AC-003-3)', () => {
  it('collapses whitespace and keeps a valid zone', () => {
    expect(createHouseholdSchema.parse({ name: '  Keluarga   Ani ', timezone: 'Asia/Makassar' })).toEqual({ name: 'Keluarga Ani', timezone: 'Asia/Makassar' });
  });
  it('rejects names outside 2–150 characters', () => {
    expect(issues({ name: '  ', timezone: 'Asia/Jakarta' })).toEqual({ name: 'required' });
    expect(issues({ name: 'A', timezone: 'Asia/Jakarta' })).toEqual({ name: 'too_short' });
    expect(issues({ name: 'x'.repeat(151), timezone: 'Asia/Jakarta' })).toEqual({ name: 'too_long' });
    expect(issues({ name: 'x'.repeat(150), timezone: 'Asia/Jakarta' })).toEqual({});
  });
  it('rejects zones that are not offered', () => {
    expect(issues({ name: 'Rumah', timezone: 'Mars/Olympus' })).toEqual({ timezone: 'invalid_timezone' });
  });
});

describe('householdHome', () => {
  it('points at the overview route', () => {
    expect(householdHome('abc')).toBe('/h/abc/overview');
  });
});
