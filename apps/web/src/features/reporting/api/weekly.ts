'use client';

import { useQuery } from '@tanstack/react-query';
import { api } from '@/shared/api/client';
import { unwrap } from '@/shared/api/problem';
import type { components } from '@/shared/api/schema';
import { reportingKeys } from './dashboard';

export type WeeklyReport = components['schemas']['WeeklyReport'];
export type ReportWeek = WeeklyReport['weeks'][number];

/** S-11: the weekly report for the weeks covering from..to (SRS-RPT-002). */
export function useWeeklyReport(householdId: string, from: string, to: string) {
  return useQuery({
    queryKey: reportingKeys.weekly(householdId, from, to),
    queryFn: async () => unwrap(await api.GET('/households/{householdId}/reports/weekly', { params: { path: { householdId }, query: { from, to } } })),
  });
}
