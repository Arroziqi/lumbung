import { describe, expect, it } from 'vitest';
import type { ReportWeek } from '../api/weekly';
import { CHART_H, lastWeeks, todayIn, weeklyChart } from './weeks';

const wk = (start: string, actual: number, target: number | null): ReportWeek => ({
  week_start: start, week_end: start, target_amount: target, actual_amount: actual, difference: null, remaining_target: null,
  over_target: target !== null && actual > target, status: 'closed', has_untracked_segments: false, segments: [],
  change_vs_previous: { amount: 0, percent: null },
});

describe('S-11 weeks', () => {
  it('8 weeks ending with the current week (prototype S-11)', () => {
    expect(lastWeeks('2026-11-18', 8)).toEqual({ from: '2026-09-28', to: '2026-11-22' });
    expect(lastWeeks('2026-11-16', 1)).toEqual({ from: '2026-11-16', to: '2026-11-22' }); // Monday
    expect(lastWeeks('2026-11-22', 1)).toEqual({ from: '2026-11-16', to: '2026-11-22' }); // Sunday
    expect(lastWeeks('2027-01-03', 2)).toEqual({ from: '2026-12-21', to: '2027-01-03' });
  });
  it('today in the household timezone', () => {
    expect(todayIn('Asia/Jakarta', new Date('2026-11-17T17:30:00Z'))).toBe('2026-11-18');
    expect(todayIn('UTC', new Date('2026-11-17T17:30:00Z'))).toBe('2026-11-17');
  });
  it('bars, target ticks and a round scale', () => {
    const g = weeklyChart([wk('2026-11-02', 500_000, 500_000), wk('2026-11-09', 0, null), wk('2026-11-16', 650_000, 500_000)]);
    expect(g.ticks.map((t) => t.label)).toEqual(['Rp0', 'Rp400 rb', 'Rp800 rb']);
    expect(g.bars).toHaveLength(3);
    expect(g.bars[1]?.top).toBeNull();
    expect(g.bars[1]?.targetY).toBeNull();
    expect(g.bars[0]?.top).toBe(g.bars[0]?.targetY); // actual = target
    expect(g.bars[2]!.top!).toBeLessThan(g.bars[2]!.targetY!); // over target: taller than the tick
    expect(g.baseY).toBeLessThan(CHART_H);
  });
});
