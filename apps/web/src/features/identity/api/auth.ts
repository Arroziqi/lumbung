'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '@/shared/api/client';
import { unwrap } from '@/shared/api/problem';
import { CSRF_HEADER, endSession, refreshSession, setAccessToken } from '@/shared/api/session';
import type { components } from '@/shared/api/schema';

export type User = components['schemas']['User'];
type AuthResponse = components['schemas']['AuthResponse'];

export const identityKeys = { session: ['identity', 'session'] as const };

/**
 * The signed-in user, or null. On first load there is no access token in memory, so the
 * refresh cookie is used to restore the session (AC-002-3: stay logged in).
 */
export function useSession() {
  return useQuery({
    queryKey: identityKeys.session,
    queryFn: async (): Promise<User | null> => {
      const r = await refreshSession();
      return r.ok ? (r.body as AuthResponse).user : null;
    },
    staleTime: Infinity,
    retry: false,
  });
}

function useStartSession() {
  const qc = useQueryClient();
  return (res: AuthResponse) => {
    setAccessToken(res.access_token);
    qc.setQueryData(identityKeys.session, res.user);
  };
}

export function useLogin() {
  const start = useStartSession();
  return useMutation({
    mutationFn: async (body: { email: string; password: string }) => unwrap(await api.POST('/auth/login', { body })),
    onSuccess: start,
  });
}

export function useRegister() {
  const start = useStartSession();
  return useMutation({
    mutationFn: async (body: { email: string; password: string; full_name: string }) =>
      unwrap(await api.POST('/auth/register', { body })),
    onSuccess: start,
  });
}

export function useLogout() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async () => {
      await api.POST('/auth/logout', { params: { header: CSRF_HEADER } });
    },
    onSettled: () => {
      setAccessToken(null);
      qc.setQueryData(identityKeys.session, null);
      qc.removeQueries({ predicate: (q) => q.queryKey[0] !== 'identity' });
      endSession();
    },
  });
}

/**
 * US-023 SRS-PRF-001: change the own name. The session user is replaced with the server's
 * answer, and other features' queries are refetched because they show member names
 * (member list, "Dicatat oleh").
 */
export function useUpdateProfile() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (body: { full_name: string }) => unwrap(await api.PATCH('/me', { body })),
    onSuccess: (user) => {
      qc.setQueryData(identityKeys.session, user);
      void qc.invalidateQueries({ predicate: (q) => q.queryKey[0] !== 'identity' });
    },
  });
}

export function useRequestReset() {
  return useMutation({
    mutationFn: async (body: { email: string }) => {
      unwrap(await api.POST('/auth/password/forgot', { body }));
    },
  });
}

export function useResetPassword() {
  return useMutation({
    mutationFn: async (body: { token: string; new_password: string }) => {
      unwrap(await api.POST('/auth/password/reset', { body }));
    },
  });
}
