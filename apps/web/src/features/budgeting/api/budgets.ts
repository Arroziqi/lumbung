'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '@/shared/api/client';
import { ApiError, unwrap } from '@/shared/api/problem';
import type { components } from '@/shared/api/schema';

export type BudgetDetail = components['schemas']['MonthlyBudgetDetail'];
export type BudgetRevision = components['schemas']['BudgetRevision'];

export const budgetKeys = {
  all: (householdId: string) => ['budgeting', householdId] as const,
  detail: (householdId: string, period: string) => ['budgeting', householdId, 'detail', period] as const,
  revisions: (householdId: string, period: string) => ['budgeting', householdId, 'revisions', period] as const,
};

/** S-10: the reconciled budget of a period, or null when there is none (404). */
export function useBudget(householdId: string, period: string) {
  return useQuery({
    queryKey: budgetKeys.detail(householdId, period),
    queryFn: async () => {
      try {
        return unwrap(await api.GET('/households/{householdId}/budgets/{period}', { params: { path: { householdId, period } } }));
      } catch (e) {
        if (e instanceof ApiError && e.code === 'not_found') return null;
        throw e;
      }
    },
    enabled: period !== '',
  });
}

/** AC-017-2: the budget history, newest first. */
export function useBudgetRevisions(householdId: string, period: string, enabled: boolean) {
  return useQuery({
    queryKey: budgetKeys.revisions(householdId, period),
    queryFn: async () => unwrap(await api.GET('/households/{householdId}/budgets/{period}/revisions', { params: { path: { householdId, period } } })).data,
    enabled,
  });
}

/** US-015 / US-017: set or change the budget (owner). */
export function usePutBudget(householdId: string, period: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (body: { amount: number; reason: string | null }) =>
      unwrap(await api.PUT('/households/{householdId}/budgets/{period}', { params: { path: { householdId, period } }, body })),
    onSuccess: (d) => {
      qc.setQueryData(budgetKeys.detail(householdId, period), d);
      void qc.invalidateQueries({ queryKey: budgetKeys.all(householdId) });
      void qc.invalidateQueries({ queryKey: ['reporting'] });
    },
  });
}
