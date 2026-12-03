'use client';

import { useTranslations } from 'next-intl';
import { useState } from 'react';
import { ApiError } from '@/shared/api/problem';
import { Button } from '@/shared/ui/button';
import { Notice } from '@/shared/ui/notice';
import { useParseEntry, type EntryDraft } from '../api/parse';

const MAX_TEXT = 8000;

/**
 * S-06 "Tulis atau tempel" (UX spec MVP 2 §3.1, US-026, US-027): a text area, examples,
 * the Lumbung table help with a prompt to copy for an AI tool, and "Baca", which sends the
 * text to parseEntry. Nothing is saved here; the drafts go back to the entry form.
 */
export function TextEntryPanel({ householdId, text, onTextChange, onDrafts }: {
  householdId: string;
  text: string;
  onTextChange: (text: string) => void;
  onDrafts: (drafts: EntryDraft[]) => void;
}) {
  const t = useTranslations('capture.text');
  const te = useTranslations('errors');
  const parse = useParseEntry(householdId);
  const [error, setError] = useState<string | null>(null);
  const [copied, setCopied] = useState(false);

  const read = () => {
    setError(null);
    if (!text.trim()) return setError(t('empty'));
    if (text.length > MAX_TEXT) return setError(t('tooLong'));
    parse.mutate(text, {
      onSuccess: onDrafts,
      onError: (err) => {
        const code = err instanceof ApiError ? err.code : 'unknown';
        setError(te.has(code) ? te(code) : te('unknown'));
      },
    });
  };

  const copyPrompt = async () => {
    try {
      await navigator.clipboard.writeText(t('help.prompt'));
      setCopied(true);
    } catch {
      setCopied(false);
    }
  };

  return (
    <div className="grid gap-4">
      <div className="grid gap-1.5">
        <label htmlFor="e-text" className="text-label text-text">{t('label')}</label>
        <textarea
          id="e-text"
          rows={6}
          value={text}
          onChange={(e) => onTextChange(e.target.value)}
          placeholder={t('placeholder')}
          aria-describedby="e-text-help"
          className="min-h-36 w-full rounded-[var(--lb-control-radius)] border-[length:var(--lb-control-border-width)] border-[var(--lb-control-border-color)] bg-[var(--lb-control-bg)] px-[var(--lb-control-padding-x)] py-2 font-mono text-body-sm text-text focus:border-[var(--lb-control-border-color-focus)] focus:outline-none"
        />
        <span id="e-text-help" className="text-caption text-text-muted">{t('examples')}</span>
      </div>
      <details>
        <summary className="cursor-pointer text-body-sm font-semibold text-primary-text">{t('help.summary')}</summary>
        <div className="mt-3 grid gap-2">
          <p className="text-body-sm text-text">{t('help.columns')}</p>
          <pre className="overflow-x-auto rounded-sm bg-surface-muted p-3 font-mono text-caption text-text">{t('help.example')}</pre>
          <div className="flex items-center gap-3">
            <Button type="button" size="sm" variant="secondary" onClick={() => void copyPrompt()}>{t('help.copy')}</Button>
            {copied ? <span role="status" className="text-caption text-text-muted">{t('help.copied')}</span> : null}
          </div>
        </div>
      </details>
      {error ? <Notice tone="danger">{error}</Notice> : null}
      <div className="flex items-center justify-between gap-3 border-t border-border pt-3">
        <span className="text-caption text-text-muted">{t('nothingSaved')}</span>
        <Button type="button" onClick={read} disabled={parse.isPending}>{parse.isPending ? t('reading') : t('read')}</Button>
      </div>
    </div>
  );
}
