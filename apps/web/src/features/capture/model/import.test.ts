import { afterEach, describe, expect, it } from 'vitest';
import type { DraftIssue } from '../api/parse';
import type { ImportColumn, ImportGroup } from '../api/imports';
import {
  canJoinAbove, columnTitle, emptyEdits, fixColumn, groupIssues, initialMapping, issueRows, joinAbove, mappingProblem,
  setFix, split, stashImportText, takeImportText, toggleSkip, toRequest,
} from './import';

const issue = (p: Partial<DraftIssue>): DraftIssue => ({ code: 'missing_amount', item_index: 0, field: 'price', choices: [], text: null, amount: null, ...p });
const group = (rows: number[], date = '2026-11-30', issues: DraftIssue[] = [], itemRows = rows): ImportGroup => ({
  rows, item_rows: itemRows,
  draft: { items: [], category_id: null, transaction_date: date, description: null, stated_total: null, total_amount: 0, issues, warnings: [], notes: [], receipt: false, mapping: null },
});
const col = (p: Partial<ImportColumn>): ImportColumn => ({ index: 0, letter: 'A', header: null, samples: [], proposed: null, ...p });

describe('import mapping (SRS-IMP-004)', () => {
  it('starts from the proposal, unrecognized columns ignored', () => {
    expect(initialMapping([col({ proposed: 'name' }), col({ index: 1, proposed: null })])).toEqual(['name', 'skip']);
  });
  it('needs the name and a price, each column once', () => {
    expect(mappingProblem(['name', 'unit_price', 'skip', 'skip'])).toBeNull();
    expect(mappingProblem(['name', 'line_total'])).toBeNull();
    expect(mappingProblem(['quantity', 'line_total'])).toBe('name_required');
    expect(mappingProblem(['name', 'quantity'])).toBe('price_required');
    expect(mappingProblem(['name', 'name', 'line_total'])).toBe('duplicate_column');
  });
  it('titles headerless columns by letter', () => {
    expect(columnTitle(col({ header: 'Harga' }), (l) => `Kolom ${l}`)).toBe('Harga');
    expect(columnTitle(col({ header: ' ', letter: 'C' }), (l) => `Kolom ${l}`)).toBe('Kolom C');
  });
});

describe('import edits (SRS-IMP-006)', () => {
  it('sends fixes per row and column with skip, joins and splits', () => {
    let e = setFix(emptyEdits, [2, 3], 'category', 'Belanja Dapur');
    e = setFix(e, [4], 'line_total', '42000');
    e = toggleSkip(toggleSkip(toggleSkip(e, 5), 6), 5);
    expect(toRequest({ sheet: 1, mapping: ['name', 'line_total'], defaultDate: '2026-12-01' }, e)).toEqual({
      sheet: 1, mapping: ['name', 'line_total'], default_date: '2026-12-01',
      fixes: [
        { row: 2, column: 'category', value: 'Belanja Dapur' },
        { row: 3, column: 'category', value: 'Belanja Dapur' },
        { row: 4, column: 'line_total', value: '42000' },
      ],
      skip: [6], joins: [], splits: [],
    });
    expect(toRequest({ sheet: 0, mapping: null, defaultDate: '' }, emptyEdits).default_date).toBeNull();
  });
  it('joins with the group above on the same date only, and splits', () => {
    const gs = [group([2, 3]), group([4]), group([5], '2026-12-01')];
    expect(canJoinAbove(gs, 0)).toBe(false);
    expect(canJoinAbove(gs, 1)).toBe(true);
    expect(canJoinAbove(gs, 2)).toBe(false);
    const joined = joinAbove(emptyEdits, gs[0]!, gs[1]!);
    expect(joined.joins).toEqual([[2, 4]]);
    // splitting a joined group undoes the join; a store group splits per row
    expect(split(joined, group([2, 3, 4]))).toEqual({ ...joined, joins: [] });
    expect(split(emptyEdits, group([2, 3])).splits).toEqual([2]);
  });
  it('chooses the column a fix edits', () => {
    expect(fixColumn(issue({ field: 'price' }), ['name', 'unit_price', 'line_total'], false)).toBe('line_total');
    expect(fixColumn(issue({ field: 'price' }), ['name', 'unit_price'], false)).toBe('unit_price');
    expect(fixColumn(issue({ code: 'missing_name', field: 'name' }), null, false)).toBe('name');
    expect(fixColumn(issue({ code: 'future_date', field: 'date' }), null, false)).toBe('date');
    expect(fixColumn(issue({ code: 'unparsed_line', field: 'line', choices: ['line_total'] }), null, false)).toBe('line_total');
    expect(fixColumn(issue({ code: 'unparsed_line', field: 'line' }), null, false)).toBeNull();
    expect(fixColumn(issue({ code: 'missing_category', field: 'category', item_index: null }), null, true)).toBe('category');
    expect(fixColumn(issue({ field: 'price' }), null, true)).toBeNull();
    expect(fixColumn(issue({ code: 'too_many_items', field: 'items' }), null, false)).toBeNull();
  });
  it('maps issues to rows', () => {
    const g = group([2, 3, 4], '2026-11-30', [issue({ item_index: 1 }), issue({ code: 'missing_category', field: 'category', item_index: null })], [2, 3, 4]);
    expect(issueRows(g.draft.issues[0]!, g)).toEqual([3]);
    expect(issueRows(g.draft.issues[1]!, g)).toEqual([2, 3, 4]);
    expect(issueRows(issue({ item_index: 9 }), g)).toEqual([2, 3, 4]);
    const split2 = groupIssues(g);
    expect(split2.group).toHaveLength(1);
    expect(split2.byItem.get(1)).toHaveLength(1);
  });
});

describe('S-06 hand-over (BR-030 rule 3)', () => {
  afterEach(() => window.sessionStorage.clear());
  it('passes the text once', () => {
    stashImportText('[29/11/26, 21.14.15] Ibu: jeruk 3k');
    expect(takeImportText()).toBe('[29/11/26, 21.14.15] Ibu: jeruk 3k');
    expect(takeImportText()).toBe('');
  });
});
