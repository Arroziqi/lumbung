'use client';

import { useQuery } from '@tanstack/react-query';
import { api } from '@/shared/api/client';
import { unwrap } from '@/shared/api/problem';
import type { components } from '@/shared/api/schema';
import { reportingKeys } from './dashboard';

export type MonthlyReport = components['schemas']['MonthlyReport'];
export type CategorySpending = components['schemas']['CategorySpending'];

/** S-12: the monthly report of a period (SRS-RPT-003). */
export function useMonthlyReport(householdId: string, period: string) {
  return useQuery({
    queryKey: reportingKeys.monthly(householdId, period),
    queryFn: async () => unwrap(await api.GET('/households/{householdId}/reports/monthly', { params: { path: { householdId }, query: { period } } })),
  });
}
