'use client';

import { useQuery } from '@tanstack/react-query';
import { api } from '@/shared/api/client';
import { unwrap } from '@/shared/api/problem';
import type { components } from '@/shared/api/schema';

export type Dashboard = components['schemas']['Dashboard'];
export type Week = components['schemas']['Week'];
export type MonthPace = components['schemas']['MonthPace'];

// Ledger and budgeting mutations invalidate ['reporting'] (frontend-feature skill step 4).
export const reportingKeys = {
  all: (householdId: string) => ['reporting', householdId] as const,
  dashboard: (householdId: string) => ['reporting', householdId, 'dashboard'] as const,
  weekly: (householdId: string, from: string, to: string) => ['reporting', householdId, 'weekly', from, to] as const,
  monthly: (householdId: string, period: string) => ['reporting', householdId, 'monthly', period] as const,
};

/** S-05: the dashboard as of today in the household timezone (SRS-RPT-001). */
export function useDashboard(householdId: string) {
  return useQuery({
    queryKey: reportingKeys.dashboard(householdId),
    queryFn: async () => unwrap(await api.GET('/households/{householdId}/dashboard', { params: { path: { householdId } } })),
  });
}
