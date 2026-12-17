'use client';

import { useMutation } from '@tanstack/react-query';
import { api } from '@/shared/api/client';
import { unwrap } from '@/shared/api/problem';
import type { components } from '@/shared/api/schema';

export type PhotoReading = components['schemas']['PhotoReading'];

/**
 * parseEntryPhoto (SRS-PHO-001, ADR-0035): the server reads the photo and the caption
 * into drafts; nothing is stored. `name` keeps the picked file's name (the test-mode OCR
 * fake answers by it).
 */
export function useParsePhoto(householdId: string) {
  return useMutation({
    mutationFn: async ({ image, name, caption }: { image: Blob; name: string; caption: string }) => {
      const body = new FormData();
      body.append('image', image, name);
      if (caption.trim()) body.append('caption', caption.trim());
      return unwrap(
        await api.POST('/households/{householdId}/entry-drafts/parse-photo', {
          params: { path: { householdId } },
          body: body as unknown as { image: string; caption?: string },
          bodySerializer: (b: unknown) => b as FormData,
        }),
      );
    },
  });
}
