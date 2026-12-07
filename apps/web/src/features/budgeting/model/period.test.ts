import { describe, expect, it } from 'vitest';
import { addDays, addPeriod, formatPercent, formatPeriod, formatPeriodLabel, formatRange, formatSegment, isMonthKey, keyStart, periodIn, suggestedBudget } from './period';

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

describe('budget periods (BR-032, BR-033, ADR-0031)', () => {
  it('labels a calendar month by name and other periods by range', () => {
    expect(formatPeriodLabel({ period: '2026-12', start: '2026-12-01', end: '2026-12-31' })).toBe('Desember 2026');
    expect(formatPeriodLabel({ period: '2026-11-25', start: '2026-11-25', end: '2026-12-24' })).toBe('25 Nov – 24 Des 2026');
    expect(formatPeriodLabel({ period: '2027-01-01', start: '2027-01-01', end: '2027-01-24' })).toBe('1–24 Jan 2027');
    expect(formatRange('2026-12-25', '2027-01-24')).toBe('25 Des 2026 – 24 Jan 2027');
  });
  it('reads period keys', () => {
    expect(isMonthKey('2026-11')).toBe(true);
    expect(isMonthKey('2026-11-25')).toBe(false);
    expect(keyStart('2026-11')).toBe('2026-11-01');
    expect(keyStart('2026-11-25')).toBe('2026-11-25');
    expect(addDays('2026-12-25', 7)).toBe('2027-01-01');
    expect(addDays('2027-03-01', -1)).toBe('2027-02-28');
  });
  it('suggests last budget × days ÷ 30, half up to Rp1.000 (TV-016, TV-018)', () => {
    expect(suggestedBudget(3_000_000, 24)).toBe(2_400_000);
    expect(suggestedBudget(3_000_000, 7)).toBe(700_000);
    expect(suggestedBudget(15_000, 1)).toBe(1_000);
    expect(suggestedBudget(14_999, 1)).toBe(0);
  });
});
