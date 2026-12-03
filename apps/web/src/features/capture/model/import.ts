import type { DraftIssue } from '../api/parse';
import type { ImportColumn, ImportGroup, ImportRequest } from '../api/imports';

// Pure state of the S-19 check step (SRS-IMP-006). The edits are not stored on the
// server: they travel with every preview and with the confirmation.

export interface Edits {
  /** `${row}:${column}` → value */
  fixes: Record<string, string>;
  skip: number[];
  joins: number[][];
  splits: number[];
}

export const emptyEdits: Edits = { fixes: {}, skip: [], joins: [], splits: [] };

/** The mapping columns a user can choose (UX spec S-19 step 2), `skip` last. */
export const mappingColumns = ['name', 'quantity', 'unit', 'unit_price', 'line_total', 'category', 'date', 'description', 'store', 'receipt', 'skip'] as const;

/** The proposed mapping; unrecognized columns are ignored until the user picks. */
export function initialMapping(columns: ImportColumn[]): string[] {
  return columns.map((c) => c.proposed ?? 'skip');
}

/** SRS-IMP-004: at least the name and one price column; each column once. */
export function mappingProblem(mapping: string[]): 'name_required' | 'price_required' | 'duplicate_column' | null {
  const used = mapping.filter((m) => m !== 'skip');
  if (new Set(used).size !== used.length) return 'duplicate_column';
  if (!used.includes('name')) return 'name_required';
  if (!used.includes('unit_price') && !used.includes('line_total')) return 'price_required';
  return null;
}

export function toRequest(base: { sheet: number; mapping: string[] | null; defaultDate: string }, e: Edits): ImportRequest {
  return {
    sheet: base.sheet,
    mapping: base.mapping as ImportRequest['mapping'],
    default_date: base.defaultDate || null,
    fixes: Object.entries(e.fixes).map(([k, value]) => {
      const [row, column] = k.split(':');
      return { row: Number(row), column: column as NonNullable<ImportRequest['fixes']>[number]['column'], value };
    }),
    skip: e.skip,
    joins: e.joins,
    splits: e.splits,
  };
}

export function setFix(e: Edits, rows: number[], column: string, value: string): Edits {
  const fixes = { ...e.fixes };
  for (const r of rows) fixes[`${r}:${column}`] = value;
  return { ...e, fixes };
}

export function toggleSkip(e: Edits, row: number): Edits {
  return { ...e, skip: e.skip.includes(row) ? e.skip.filter((r) => r !== row) : [...e.skip, row] };
}

/** "Gabung dengan atas": one transaction with the group above (same date only, BR-023). */
export function joinAbove(e: Edits, above: ImportGroup, group: ImportGroup): Edits {
  return { ...e, joins: [...e.joins, [first(above), first(group)]] };
}

/** The first source row of a group (a group always has one). */
export const first = (g: ImportGroup): number => g.rows[0] ?? 0;

/**
 * "Pisahkan": undo the joins that formed the group; a group formed by BR-023 (same
 * store or receipt) becomes one transaction per row.
 */
export function split(e: Edits, group: ImportGroup): Edits {
  const rows = new Set(group.rows);
  const joins = e.joins.filter((j) => !j.some((r) => rows.has(r)));
  if (joins.length !== e.joins.length) return { ...e, joins };
  return { ...e, splits: [...e.splits, first(group)] };
}

/** A group can be joined with the one above when both are on the same date. */
export function canJoinAbove(groups: ImportGroup[], i: number): boolean {
  const above = groups[i - 1];
  const g = groups[i];
  return i > 0 && above !== undefined && g !== undefined && above.draft.transaction_date === g.draft.transaction_date;
}

/**
 * The column a fix of this issue edits, or null when the row can only be skipped.
 * Category issues are fixed for the whole group; a WhatsApp message only takes a
 * category here (its text is fixed by pasting it again in S-06).
 */
export function fixColumn(issue: DraftIssue, mapping: string[] | null, whatsapp: boolean): string | null {
  if (issue.field === 'category') return 'category';
  if (whatsapp) return null;
  switch (issue.field) {
    case 'name':
      return 'name';
    case 'price':
      return mapping?.includes('line_total') ? 'line_total' : 'unit_price';
    case 'date':
      return 'date';
    case 'line':
      return issue.choices[0] && issue.choices[0] !== 'skip' ? issue.choices[0] : null;
    default:
      return null;
  }
}

/** The source rows an issue is about: its item's row, or every row of the group. */
export function issueRows(issue: DraftIssue, group: ImportGroup): number[] {
  if (issue.item_index === null) return group.rows;
  const row = group.item_rows[issue.item_index];
  return row === undefined ? group.rows : [row];
}

/** Issues shown on one item (by its row) and on the group itself. */
export function groupIssues(group: ImportGroup): { byItem: Map<number, DraftIssue[]>; group: DraftIssue[] } {
  const byItem = new Map<number, DraftIssue[]>();
  const own: DraftIssue[] = [];
  for (const x of group.draft.issues) {
    if (x.item_index === null) own.push(x);
    else byItem.set(x.item_index, [...(byItem.get(x.item_index) ?? []), x]);
  }
  return { byItem, group: own };
}

/** "Kolom C" for a headerless column. */
export function columnTitle(c: ImportColumn, fallback: (letter: string) => string): string {
  return c.header?.trim() ? c.header : fallback(c.letter);
}

// S-06 hands a long or multi-message text to S-19 (BR-030 rule 3, UX spec MVP 2 §3.1).
const handoffKey = 'lumbung.import.text';

export function stashImportText(text: string): void {
  try {
    window.sessionStorage.setItem(handoffKey, text);
  } catch {
    // storage disabled: S-19 opens empty
  }
}

export function takeImportText(): string {
  try {
    const v = window.sessionStorage.getItem(handoffKey) ?? '';
    window.sessionStorage.removeItem(handoffKey);
    return v;
  } catch {
    return '';
  }
}
