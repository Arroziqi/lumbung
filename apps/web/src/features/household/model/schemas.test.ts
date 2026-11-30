import { describe, expect, it } from 'vitest';
import { createHouseholdSchema, formatJoined, householdHome, timezoneOptions, updateHouseholdSchema } from './schemas';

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

describe('formatJoined', () => {
  it('uses the household timezone', () => {
    // 2026-11-26T18:30Z is already 27 Nov in Jakarta (UTC+7) but 26 Nov in UTC.
    expect(formatJoined('2026-11-26T18:30:00Z', 'Asia/Jakarta')).toBe('27 Nov 2026');
    expect(formatJoined('2026-11-26T18:30:00Z', 'UTC')).toBe('26 Nov 2026');
  });
});

describe('timezoneOptions', () => {
  it('adds an unlisted current zone once', () => {
    expect(timezoneOptions('Asia/Jakarta')).toEqual(['Asia/Jakarta', 'Asia/Makassar', 'Asia/Jayapura']);
    expect(timezoneOptions('Europe/Amsterdam')).toEqual(['Asia/Jakarta', 'Asia/Makassar', 'Asia/Jayapura', 'Europe/Amsterdam']);
  });
});

describe('updateHouseholdSchema (SRS-HH-014)', () => {
  it('normalizes the name and accepts any non-empty zone', () => {
    expect(updateHouseholdSchema.parse({ name: ' Rumah  Ani ', timezone: 'Europe/Amsterdam' })).toEqual({ name: 'Rumah Ani', timezone: 'Europe/Amsterdam' });
    expect(updateHouseholdSchema.safeParse({ name: 'A', timezone: 'Asia/Jakarta' }).success).toBe(false);
  });
});
