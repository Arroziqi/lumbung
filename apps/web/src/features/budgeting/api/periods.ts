'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '@/shared/api/client';
import { unwrap } from '@/shared/api/problem';
import type { components } from '@/shared/api/schema';
import { addDays, keyStart } from '../model/period';

export type PeriodRange = components['schemas']['PeriodRange'];
export type PeriodSettings = components['schemas']['BudgetPeriodSettings'];

export const periodKeys = {
  settings: (householdId: string) => ['budgeting', householdId, 'period-settings'] as const,
  around: (householdId: string, key: string) => ['budgeting', householdId, 'periods', key] as const,
};

/** S-22: the start day, the current period and the pending change (SRS-PER-001). */
export function usePeriodSettings(householdId: string) {
  return useQuery({
    queryKey: periodKeys.settings(householdId),
    queryFn: async () => unwrap(await api.GET('/households/{householdId}/budget-period', { params: { path: { householdId } } })),
  });
}

function useAfterChange(householdId: string) {
  const qc = useQueryClient();
  return (d: PeriodSettings) => {
    qc.setQueryData(periodKeys.settings(householdId), d);
    void qc.invalidateQueries({ queryKey: ['budgeting', householdId] });
    void qc.invalidateQueries({ queryKey: ['reporting'] });
  };
}

/** S-22, SRS-PER-002: the owner changes the start day (BR-033). */
export function useChangeStartDay(householdId: string) {
  const done = useAfterChange(householdId);
  return useMutation({
    mutationFn: async (startDay: number) =>
      unwrap(await api.PUT('/households/{householdId}/budget-period', { params: { path: { householdId } }, body: { start_day: startDay } })),
    onSuccess: done,
  });
}

/** S-22: the owner cancels the pending change. */
export function useCancelPeriodChange(householdId: string) {
  const done = useAfterChange(householdId);
  return useMutation({
    mutationFn: async () =>
      unwrap(await api.DELETE('/households/{householdId}/budget-period/pending-change', { params: { path: { householdId } } })),
    onSuccess: done,
  });
}

/** The period named by key with the one before and after it (navigation, labels by range). */
export function usePeriodsAround(householdId: string, key: string) {
  const start = keyStart(key);
  return useQuery({
    queryKey: periodKeys.around(householdId, key),
    queryFn: async () => {
      const data = unwrap(
        await api.GET('/households/{householdId}/budget-periods', {
          params: { path: { householdId }, query: { from: addDays(start, -62), to: addDays(start, 62) } },
        }),
      ).data;
      const i = data.findIndex((p) => p.start === start);
      return { current: i >= 0 ? data[i] : undefined, prev: i > 0 ? data[i - 1] : undefined, next: i >= 0 ? data[i + 1] : undefined };
    },
  });
}
