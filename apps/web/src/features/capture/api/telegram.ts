'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '@/shared/api/client';
import { unwrap } from '@/shared/api/problem';
import type { components } from '@/shared/api/schema';

export type TelegramStatus = components['schemas']['TelegramStatus'];
export type TelegramLinkCode = components['schemas']['TelegramLinkCode'];

export const telegramKeys = { status: ['capture', 'telegram'] as const };

/**
 * getTelegramLink (SRS-CHN-010, 011). While a code is shown the card polls every 3 s so
 * the link appears without a reload (UX spec MVP 2 §3.2).
 */
export function useTelegramStatus(poll: boolean) {
  return useQuery({
    queryKey: telegramKeys.status,
    queryFn: async () => unwrap(await api.GET('/me/telegram')),
    refetchInterval: poll ? 3000 : false,
  });
}

/** createTelegramLinkCode (SRS-CHN-001..003): the code is returned once. */
export function useCreateLinkCode() {
  return useMutation({
    mutationFn: async () => unwrap(await api.POST('/me/telegram/link-code')),
  });
}

/** updateTelegramLink (SRS-RCP-004): the weekly recap switch; the response is the status. */
export function useSetRecap() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async (recap_enabled: boolean) => unwrap(await api.PATCH('/me/telegram', { body: { recap_enabled } })),
    onSuccess: (status) => qc.setQueryData(telegramKeys.status, status),
  });
}

/** unlinkTelegram (SRS-CHN-006). */
export function useUnlinkTelegram() {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async () => {
      unwrap(await api.DELETE('/me/telegram'));
    },
    onSuccess: () => qc.invalidateQueries({ queryKey: telegramKeys.status }),
  });
}
