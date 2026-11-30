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

export type Member = components['schemas']['Member'];
type UpdateHouseholdRequest = components['schemas']['UpdateHouseholdRequest'];
type Role = components['schemas']['Role'];

export const memberKeys = { list: (householdId: string) => ['household', 'members', householdId] as const };

/** Active members, oldest first (AC-007-1). */
export function useMembers(householdId: string) {
  return useQuery({
    queryKey: memberKeys.list(householdId),
    queryFn: async () =>
      unwrap(await api.GET('/households/{householdId}/members', { params: { path: { householdId } } })).data,
  });
}

/** US-007: promote or demote (owner); `last_owner` when no owner would remain. */
export function useChangeRole(householdId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async ({ memberId, role }: { memberId: string; role: Role }) =>
      unwrap(await api.PATCH('/households/{householdId}/members/{memberId}', { params: { path: { householdId, memberId } }, body: { role } })),
    onSettled: () => qc.invalidateQueries({ queryKey: householdKeys.all }),
  });
}

/** US-007 remove a member, or US-008 leave (own membership). */
export function useRemoveMember(householdId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (memberId: string) => {
      unwrap(await api.DELETE('/households/{householdId}/members/{memberId}', { params: { path: { householdId, memberId } } }));
    },
    onSettled: () => qc.invalidateQueries({ queryKey: householdKeys.all }),
  });
}

/** US-008: rename or change the timezone (owner). */
export function useUpdateHousehold(householdId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (body: UpdateHouseholdRequest) =>
      unwrap(await api.PATCH('/households/{householdId}', { params: { path: { householdId } }, body })),
    onSuccess: (h) => {
      qc.setQueryData(householdKeys.detail(h.id), h);
      void qc.invalidateQueries({ queryKey: householdKeys.mine });
    },
  });
}
