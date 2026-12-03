'use client';

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { api } from '@/shared/api/client';
import { unwrap } from '@/shared/api/problem';
import type { components } from '@/shared/api/schema';

export type Import = components['schemas']['Import'];
export type ImportColumn = components['schemas']['ImportColumn'];
export type ImportPreview = components['schemas']['ImportPreview'];
export type ImportGroup = components['schemas']['ImportGroup'];
export type ImportRequest = components['schemas']['ImportRequest'];
export type ImportResult = components['schemas']['ImportResult'];
export type CategoryOption = { id: string; name: string };

/** The source of step 1: a CSV/XLSX file or text pasted from a spreadsheet. */
export type ImportSource = { file: File } | { text: string };

/**
 * startImport (SRS-IMP-001): the request body is the file itself or the pasted text, so
 * a 1 MB file fits the API's body limit. text/plain is a paste; anything else is sniffed
 * by the server (ZIP → XLSX, else CSV).
 */
export function useStartImport(householdId: string) {
  return useMutation({
    mutationFn: async (source: ImportSource) => {
      const isFile = 'file' in source;
      const body = isFile ? source.file : source.text;
      const contentType = isFile ? source.file.type || 'application/octet-stream' : 'text/plain; charset=utf-8';
      return unwrap(
        await api.POST('/households/{householdId}/imports', {
          params: { path: { householdId } },
          body: body as unknown as string,
          bodySerializer: (b: unknown) => b as BodyInit,
          headers: { 'Content-Type': contentType },
        }),
      );
    },
  });
}

/** getImport: the mapping step of another XLSX sheet. */
export function useImportSheet(householdId: string) {
  return useMutation({
    mutationFn: async ({ id, sheet }: { id: string; sheet: number }) =>
      unwrap(await api.GET('/households/{householdId}/imports/{importId}', { params: { path: { householdId, importId: id }, query: { sheet } } })),
  });
}

/** previewImport (SRS-IMP-005, 006): nothing is stored; edits travel with each call. */
export function usePreviewImport(householdId: string) {
  return useMutation({
    mutationFn: async ({ id, body }: { id: string; body: ImportRequest }) =>
      unwrap(await api.POST('/households/{householdId}/imports/{importId}/preview', { params: { path: { householdId, importId: id } }, body })),
  });
}

/**
 * confirmImport (SRS-IMP-007): every transaction in one database transaction. The key is
 * kept by the caller for the attempt, so a retry after a lost response records nothing
 * twice (BR-024). Ledger figures change, so their queries are refreshed.
 */
export function useConfirmImport(householdId: string) {
  const qc = useQueryClient();
  return useMutation({
    mutationFn: async ({ id, key, body }: { id: string; key: string; body: ImportRequest }) =>
      unwrap(
        await api.POST('/households/{householdId}/imports/{importId}/confirm', {
          params: { path: { householdId, importId: id }, header: { 'Idempotency-Key': key } },
          body,
        }),
      ),
    onSuccess: () => {
      void qc.invalidateQueries({ queryKey: ['ledger'] });
      void qc.invalidateQueries({ queryKey: ['budgeting'] });
      void qc.invalidateQueries({ queryKey: ['reporting'] });
    },
  });
}

/** Active categories for the category fix (names, BR-019 rule 1). */
export function useImportCategories(householdId: string) {
  return useQuery({
    queryKey: ['capture', 'categories', householdId],
    queryFn: async (): Promise<CategoryOption[]> =>
      unwrap(await api.GET('/households/{householdId}/categories', { params: { path: { householdId }, query: { include_archived: false } } })).data.map((c) => ({ id: c.id, name: c.name })),
  });
}
