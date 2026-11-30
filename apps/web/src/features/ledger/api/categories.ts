'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '@/shared/api/client';
import { unwrap } from '@/shared/api/problem';
import type { components } from '@/shared/api/schema';

export type Category = components['schemas']['Category'];

export const categoryKeys = {
  all: (householdId: string) => ['ledger', 'categories', householdId] as const,
  list: (householdId: string, includeArchived: boolean) => ['ledger', 'categories', householdId, includeArchived] as const,
};

/** Categories by sort order; archived ones only when asked (SRS-CAT-004). */
export function useCategories(householdId: string, includeArchived = false) {
  return useQuery({
    queryKey: categoryKeys.list(householdId, includeArchived),
    queryFn: async () =>
      unwrap(await api.GET('/households/{householdId}/categories', { params: { path: { householdId }, query: { include_archived: includeArchived } } })).data,
  });
}

/** US-014 AC-014-1: create (owner). */
export function useCreateCategory(householdId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (name: string) =>
      unwrap(await api.POST('/households/{householdId}/categories', { params: { path: { householdId } }, body: { name } })),
    onSettled: () => qc.invalidateQueries({ queryKey: categoryKeys.all(householdId) }),
  });
}

/** Rename (owner, SRS-CAT-002). */
export function useRenameCategory(householdId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async ({ id, name }: { id: string; name: string }) =>
      unwrap(await api.PATCH('/households/{householdId}/categories/{categoryId}', { params: { path: { householdId, categoryId: id } }, body: { name } })),
    onSettled: () => qc.invalidateQueries({ queryKey: categoryKeys.all(householdId) }),
  });
}

/** AC-014-3: archive (owner); never deleted. */
export function useArchiveCategory(householdId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (id: string) => {
      unwrap(await api.DELETE('/households/{householdId}/categories/{categoryId}', { params: { path: { householdId, categoryId: id } } }));
    },
    onSettled: () => qc.invalidateQueries({ queryKey: categoryKeys.all(householdId) }),
  });
}
