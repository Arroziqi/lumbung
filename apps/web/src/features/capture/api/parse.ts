'use client';

import { useMutation } from '@tanstack/react-query';
import { api } from '@/shared/api/client';
import { unwrap } from '@/shared/api/problem';
import type { components } from '@/shared/api/schema';

export type EntryDraft = components['schemas']['EntryDraft'];
export type DraftItem = components['schemas']['DraftItem'];
export type DraftIssue = components['schemas']['DraftIssue'];
export type DraftNote = components['schemas']['DraftNote'];
export type DraftWarning = components['schemas']['DraftWarning'];

/** parseEntry (SRS-PRS-008): the server reads the text into drafts; nothing is stored. */
export function useParseEntry(householdId: string) {
  return useMutation({
    mutationFn: async (text: string) =>
      unwrap(await api.POST('/households/{householdId}/entry-drafts/parse', { params: { path: { householdId } }, body: { text } })).drafts,
  });
}
