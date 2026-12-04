import { describe, expect, it } from 'vitest';
import type { DraftIssue } from '../api/parse';
import { fixKind, issueMessage, noteMessage, warningMessage } from './messages';

const issue = (p: Partial<DraftIssue>): DraftIssue => ({ code: 'missing_amount', item_index: 0, field: 'price', choices: [], text: null, amount: null, ...p });

describe('draft messages (BR-021, UX spec MVP 2 §3.1)', () => {
  it('names the unknown tag and the unreadable line', () => {
    expect(issueMessage(issue({ code: 'unknown_category', field: 'category', text: 'b', choices: ['x'] }))).toEqual({ key: 'issues.unknown_category', values: { text: 'b' } });
    expect(issueMessage(issue({ code: 'unparsed_line', text: '???' })).values.text).toBe('???');
  });
  it('asks which item a receipt-level discount belongs to', () => {
    expect(issueMessage(issue({ code: 'ambiguous_discount', amount: 1300, choices: ['0', '1'] }))).toEqual({ key: 'issues.ambiguous_discount_pick', values: { amount: 'Rp1.300' } });
    expect(issueMessage(issue({ code: 'ambiguous_discount', amount: 2000 })).key).toBe('issues.ambiguous_discount');
  });
  it('lists guessed columns with labels', () => {
    expect(issueMessage(issue({ code: 'columns_guessed', choices: ['name', 'line_total'] }), (c) => c.toUpperCase()).values.columns).toBe('NAME · LINE_TOTAL');
  });
  it('formats notes and the total mismatch', () => {
    expect(noteMessage({ code: 'read_as_thousands', amount: 10000 })).toEqual({ key: 'notes.read_as_thousands', values: { amount: 'Rp10.000' } });
    expect(warningMessage({ code: 'total_mismatch', stated_amount: 19000, total_amount: 17000, duplicate: null }).values).toEqual({ stated: 'Rp19.000', total: 'Rp17.000', diff: 'Rp2.000' });
    expect(warningMessage({
      code: 'possible_duplicate', stated_amount: null, total_amount: 10000,
      duplicate: { transaction_id: 'x', title: 'Teh', total_amount: 10000, transaction_date: '2026-12-02' },
    })).toEqual({ key: 'warnings.possible_duplicate', values: { title: 'Teh', total: 'Rp10.000' } });
  });
  it('tells how an issue is fixed', () => {
    expect(fixKind(issue({ code: 'ambiguous_amount', choices: ['10000', '12000'] }))).toBe('choices');
    expect(fixKind(issue({ code: 'columns_guessed', choices: ['name'] }))).toBe('dismiss');
    expect(fixKind(issue({ code: 'missing_amount' }))).toBe('field');
  });
});
