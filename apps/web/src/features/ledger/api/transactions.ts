'use client';

import { useInfiniteQuery, useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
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

type RecordIncomeRequest = components['schemas']['RecordIncomeRequest'];

/** US-038: record income (SRS-INC-001); it never changes spending, but reports show it. */
export function useRecordIncome(householdId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (body: RecordIncomeRequest) =>
      unwrap(await api.POST('/households/{householdId}/incomes', { params: { path: { householdId } }, body })),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: transactionKeys.all(householdId) });
      void qc.invalidateQueries({ queryKey: ['reporting'] });
    },
  });
}

export type TransactionList = components['schemas']['TransactionList'];
type UpdateTransactionRequest = components['schemas']['UpdateTransactionRequest'];

export interface HistoryFilter {
  from?: string;
  to?: string;
  categoryId?: string;
  q?: string;
  /** MVP 3: expenses or income only; both when unset. */
  type?: 'expense' | 'income';
}

const PAGE_SIZE = 20;

/** S-08 history (US-013): pages of 20, newest first, loaded with "Muat lagi". */
export function useTransactions(householdId: string, f: HistoryFilter) {
  return useInfiniteQuery({
    queryKey: [...transactionKeys.all(householdId), 'list', f] as const,
    initialPageParam: 1,
    queryFn: async ({ pageParam }) =>
      unwrap(await api.GET('/households/{householdId}/transactions', {
        params: {
          path: { householdId },
          query: { from: f.from, to: f.to, category_id: f.categoryId || undefined, q: f.q?.trim() || undefined, type: f.type, page: pageParam, page_size: PAGE_SIZE },
        },
      })),
    getNextPageParam: (last) => (last.meta.page < last.meta.total_pages ? last.meta.page + 1 : undefined),
  });
}

/** S-09 detail. */
export function useTransaction(householdId: string, id: string) {
  return useQuery({
    queryKey: [...transactionKeys.all(householdId), 'detail', id] as const,
    queryFn: async () => unwrap(await api.GET('/households/{householdId}/transactions/{transactionId}', { params: { path: { householdId, transactionId: id } } })),
    retry: false,
  });
}

function useLedgerChange(householdId: string) {
  const qc = useQueryClient();
  return () => {
    void qc.invalidateQueries({ queryKey: transactionKeys.all(householdId) });
    void qc.invalidateQueries({ queryKey: ['budgeting'] });
    void qc.invalidateQueries({ queryKey: ['reporting'] });
  };
}

/** US-011: edit with the version that was read (409 `version_conflict` when stale). */
export function useUpdateTransaction(householdId: string) {
  const changed = useLedgerChange(householdId);
  return useMutation({
    mutationFn: async ({ id, body }: { id: string; body: UpdateTransactionRequest }) =>
      unwrap(await api.PATCH('/households/{householdId}/transactions/{transactionId}', { params: { path: { householdId, transactionId: id } }, body })),
    onSuccess: changed,
  });
}

/** US-012: soft delete (also the toast's "Batalkan" right after recording). */
export function useDeleteTransaction(householdId: string) {
  const changed = useLedgerChange(householdId);
  return useMutation({
    mutationFn: async (id: string) => {
      unwrap(await api.DELETE('/households/{householdId}/transactions/{transactionId}', { params: { path: { householdId, transactionId: id } } }));
    },
    onSuccess: changed,
  });
}

export type ItemSuggestion = components['schemas']['ItemSuggestion'];

/** AC-009-5 / SRS-TRX-014: frequent names and prices for the entry form. */
export function useItemSuggestions(householdId: string, q: string, enabled = true) {
  return useQuery({
    queryKey: [...transactionKeys.all(householdId), 'suggestions', q.trim().toLowerCase()] as const,
    queryFn: async () =>
      unwrap(await api.GET('/households/{householdId}/item-suggestions', { params: { path: { householdId }, query: { q: q.trim() || undefined, limit: 5 } } })),
    enabled,
    staleTime: 60_000,
    placeholderData: (prev) => prev,
  });
}
