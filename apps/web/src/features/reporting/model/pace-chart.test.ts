import { describe, expect, it } from 'vitest';
import type { MonthPace } from '../api/dashboard';
import { PACE_H, paceGeometry } from './pace-chart';

function pace(budget: number | null, elapsed: number, n = 30): MonthPace {
  let cum = 0;
  return {
    days_in_month: n,
    days_elapsed: elapsed,
    actual_to_date: elapsed * 1_000,
    planned_to_date: budget === null ? null : Math.round((budget * elapsed) / n),
    difference: null,
    days: Array.from({ length: n }, (_, i) => {
      if (i < elapsed) cum += 1_000;
      return {
        date: `2026-11-${String(i + 1).padStart(2, '0')}`,
        cumulative_actual: i < elapsed ? cum : null,
        planned_cumulative: budget === null ? null : Math.round((budget * (i + 1)) / n),
      };
    }),
  };
}

describe('paceGeometry (SRS-RPT-008 chart)', () => {
  it('draws actual up to the as-of day and the plan for every day', () => {
    const g = paceGeometry(pace(60_000, 25), 60_000);
    expect(g.actual.split(' ')).toHaveLength(25);
    expect(g.planned?.split(' ')).toHaveLength(30);
    expect(g.columns).toHaveLength(30);
    expect(g.end?.value).toBe(25_000);
    expect(g.budgetY).not.toBeNull();
    expect(g.budgetY!).toBeLessThan(g.baseY);
    expect(g.baseY).toBeLessThanOrEqual(PACE_H);
    expect(g.ticks.map((t) => t.day)).toEqual([1, 8, 15, 22, 30]);
  });
  it('has no plan line or budget line without a budget', () => {
    const g = paceGeometry(pace(null, 3), null);
    expect(g.planned).toBeNull();
    expect(g.budgetY).toBeNull();
    expect(g.area.startsWith('4,')).toBe(true);
  });
});
