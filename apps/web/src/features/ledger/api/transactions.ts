'use client';

import { useMutation, useQueryClient } from '@tanstack/react-query';
import { api } from '@/shared/api/client';
import { unwrap } from '@/shared/api/problem';
import type { components } from '@/shared/api/schema';

export type Transaction = components['schemas']['Transaction'];
type RecordTransactionRequest = components['schemas']['RecordTransactionRequest'];

export const transactionKeys = { all: (householdId: string) => ['ledger', 'transactions', householdId] as const };

/**
 * US-009 / US-010: record an expense. A ledger change affects budgets and reports, so
 * their queries are invalidated too (frontend-feature skill step 4).
 */
export function useRecordTransaction(householdId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (body: RecordTransactionRequest) =>
      unwrap(await api.POST('/households/{householdId}/transactions', { params: { path: { householdId } }, body })),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: transactionKeys.all(householdId) });
      void qc.invalidateQueries({ queryKey: ['budgeting'] });
      void qc.invalidateQueries({ queryKey: ['reporting'] });
    },
  });
}
