'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '@/shared/api/client';
import { unwrap } from '@/shared/api/problem';
import type { components } from '@/shared/api/schema';

export type Household = components['schemas']['Household'];
type CreateHouseholdRequest = components['schemas']['CreateHouseholdRequest'];

export const householdKeys = {
  all: ['household'] as const,
  mine: ['household', 'mine'] as const,
  detail: (id: string) => ['household', 'detail', id] as const,
};

/** Households of the signed-in user, oldest membership first (OQ-11). */
export function useMyHouseholds() {
  return useQuery({
    queryKey: householdKeys.mine,
    queryFn: async () => unwrap(await api.GET('/me/households')).data,
  });
}

/** One household; 404 for non-members (SRS-HH-013) surfaces as ApiError `not_found`. */
export function useHousehold(id: string) {
  return useQuery({
    queryKey: householdKeys.detail(id),
    queryFn: async () => unwrap(await api.GET('/households/{householdId}', { params: { path: { householdId: id } } })),
    retry: false,
  });
}

/** US-003: create a household; the caller becomes its owner. */
export function useCreateHousehold() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (body: CreateHouseholdRequest) => unwrap(await api.POST('/households', { body })),
    onSuccess: (h) => {
      qc.setQueryData(householdKeys.detail(h.id), h);
      void qc.invalidateQueries({ queryKey: householdKeys.mine });
    },
  });
}
