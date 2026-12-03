'use client';

import { useTranslations } from 'next-intl';
import { formatIDR } from '@/shared/lib/money';
import { Icon } from '@/shared/ui/icon';
import type { DraftIssue } from '../api/parse';
import { fixKind, issueMessage } from '../model/messages';

/**
 * IssueNote molecule (UX spec MVP 2 §3.1): an icon and text under the field it concerns,
 * in warning tone, with the fixes as buttons. `label` names a choice (a category name, an
 * item name); amounts and dates are formatted here.
 */
export function IssueNote({ issue, id, onFix, label }: {
  issue: DraftIssue;
  id?: string;
  onFix: (value: string | null) => void;
  label?: (choice: string) => string;
}) {
  const t = useTranslations('capture');
  const m = issueMessage(issue, (c) => (t.has(`columns.${c}`) ? t(`columns.${c}`) : c));
  const kind = fixKind(issue);
  const choiceText = (c: string) => {
    if (label) return label(c);
    if (issue.code === 'ambiguous_amount') return t('choices.use', { value: formatIDR(Number(c)) });
    return c;
  };
  return (
    <div id={id} role="status" className="flex items-start gap-2 rounded-sm bg-warning-soft px-3 py-2 text-body-sm text-warning-text">
      <Icon name="alert" className="mt-0.5 shrink-0" />
      <div className="grid gap-1.5">
        <span>{t(m.key, m.values)}</span>
        {kind !== 'field' ? (
          <div className="flex flex-wrap gap-2">
            {kind === 'choices'
              ? issue.choices.map((c) => (
                  <button key={c} type="button" onClick={() => onFix(c)}
                    className="min-h-9 rounded-full border border-border-strong bg-surface px-3 text-body-sm font-medium text-text hover:bg-surface-muted focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus-ring">
                    {choiceText(c)}
                  </button>
                ))
              : (
                  <button type="button" onClick={() => onFix(null)}
                    className="min-h-9 rounded-full border border-border-strong bg-surface px-3 text-body-sm font-medium text-text hover:bg-surface-muted focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-focus-ring">
                    {t(issue.code === 'columns_guessed' ? 'choices.ok' : 'choices.ignore')}
                  </button>
                )}
          </div>
        ) : null}
      </div>
    </div>
  );
}
