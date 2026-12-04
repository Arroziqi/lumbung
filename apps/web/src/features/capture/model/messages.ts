import { formatIDR } from '@/shared/lib/money';
import type { DraftIssue, DraftNote, DraftWarning } from '../api/parse';

// Message keys and values of the drafts (BR-021 issues, notes, warnings) under the
// `capture` i18n namespace. Pure, so the copy rules are unit-tested.

export interface Message {
  key: string;
  values: Record<string, string | number>;
}

/** Issue text; `columns` turns column codes into labels (capture.columns.*). */
export function issueMessage(issue: DraftIssue, columnLabel: (c: string) => string = (c) => c): Message {
  const amount = issue.amount !== null ? formatIDR(issue.amount) : '';
  switch (issue.code) {
    case 'ambiguous_discount':
      return { key: issue.choices.length ? 'issues.ambiguous_discount_pick' : 'issues.ambiguous_discount', values: { amount } };
    case 'unknown_category':
    case 'unparsed_line':
      return { key: `issues.${issue.code}`, values: { text: issue.text ?? '' } };
    case 'columns_guessed':
      return { key: 'issues.columns_guessed', values: { columns: issue.choices.map(columnLabel).join(' · ') } };
    default:
      return { key: `issues.${issue.code}`, values: {} };
  }
}

export function noteMessage(note: DraftNote): Message {
  return { key: `notes.${note.code}`, values: { amount: note.amount !== null ? formatIDR(note.amount) : '' } };
}

export function warningMessage(w: DraftWarning): Message {
  if (w.code === 'possible_duplicate') {
    return { key: 'warnings.possible_duplicate', values: { title: w.duplicate?.title ?? '', total: formatIDR(w.duplicate?.total_amount ?? w.total_amount) } };
  }
  const stated = w.stated_amount ?? w.total_amount;
  return {
    key: `warnings.${w.code}`,
    values: { stated: formatIDR(stated), total: formatIDR(w.total_amount), diff: formatIDR(Math.abs(stated - w.total_amount)) },
  };
}

/**
 * Fix choices an issue offers as buttons (UX spec MVP 2 §3.1). `columns_guessed` and
 * `unparsed_line` offer a dismiss instead; `missing_*` are fixed in the field itself.
 */
export function fixKind(issue: DraftIssue): 'choices' | 'dismiss' | 'field' {
  if (issue.code === 'columns_guessed' || issue.code === 'unparsed_line') return 'dismiss';
  if (issue.choices.length) return 'choices';
  return 'field';
}
