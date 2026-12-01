import { describe, expect, it } from 'vitest';
import { addPeriod, formatCompact, formatPercent, formatPeriod, formatWeek, monthProgress, paceVerdict } from './format';

describe('reporting format (UX spec §6)', () => {
  it('percent with one decimal, Indonesian style and a real minus (AC-019-3)', () => {
    expect(formatPercent(85)).toBe('85,0');
    expect(formatPercent(92.3)).toBe('92,3');
    expect(formatPercent(-10)).toBe('−10,0');
    expect(formatPercent(0)).toBe('0,0');
  });
  it('week ranges in one or two months', () => {
    expect(formatWeek('2026-11-16', '2026-11-22')).toBe('16–22 Nov');
    expect(formatWeek('2026-11-30', '2026-12-06')).toBe('30 Nov – 6 Des');
    expect(formatWeek('2026-11-30', '2026-11-30')).toBe('30 Nov');
  });
  it('compact chart labels', () => {
    expect(formatCompact(1_700_000)).toBe('Rp1,7 jt');
    expect(formatCompact(2_000_000)).toBe('Rp2 jt');
    expect(formatCompact(1_845_000)).toBe('Rp1,8 jt');
    expect(formatCompact(850_000)).toBe('Rp850 rb');
    expect(formatCompact(900)).toBe('Rp900');
    expect(formatCompact(-1_500)).toBe('−Rp1 rb');
  });
  it('month progress and pace verdict (AC-018-4: 25 of 30 days → 83%)', () => {
    expect(monthProgress(25, 30)).toBe(83);
    expect(paceVerdict(178_333)).toBe('above');
    expect(paceVerdict(-1)).toBe('below');
    expect(paceVerdict(0)).toBe('on');
  });
  it('periods', () => {
    expect(formatPeriod('2026-11')).toBe('November 2026');
    expect(addPeriod('2026-12', 1)).toBe('2027-01');
    expect(addPeriod('2026-01', -1)).toBe('2025-12');
  });
});
