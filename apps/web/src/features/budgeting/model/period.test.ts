import { describe, expect, it } from 'vitest';
import { addPeriod, formatPercent, formatPeriod, formatSegment, periodIn } from './period';

describe('S-10 period helpers', () => {
  it('moves across years', () => {
    expect(addPeriod('2026-12', 1)).toBe('2027-01');
    expect(addPeriod('2027-01', -1)).toBe('2026-12');
    expect(addPeriod('2026-11', 12)).toBe('2027-11');
  });
  it('formats months, segments and percents for people', () => {
    expect(formatPeriod('2026-11')).toBe('November 2026');
    expect(formatSegment('2026-11-02', '2026-11-08')).toBe('2–8 Nov');
    expect(formatSegment('2026-11-30', '2026-11-30')).toBe('30 Nov');
    expect(formatPercent(22.5)).toBe('22,5');
    expect(formatPercent(100)).toBe('100');
  });
  it('knows the current period in the household timezone', () => {
    expect(periodIn('Asia/Jakarta', new Date('2026-11-30T18:00:00Z'))).toBe('2026-12');
    expect(periodIn('UTC', new Date('2026-11-30T18:00:00Z'))).toBe('2026-11');
  });
});
