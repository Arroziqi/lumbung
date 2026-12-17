'use client';

import { useTranslations } from 'next-intl';
import { useEffect, useRef, useState } from 'react';
import { ApiError } from '@/shared/api/problem';
import { Button } from '@/shared/ui/button';
import { Notice } from '@/shared/ui/notice';
import { useParsePhoto, type PhotoReading } from '../api/photo';
import { fallbackText, PHOTO_ACCEPT, PhotoImageError, preparePhoto, type PhotoProblem } from '../lib/photo-image';

const MAX_CAPTION = 500;

/** The API's 422 field codes for the image (contract parseEntryPhoto). */
const imageProblem: Record<string, PhotoProblem> = { unsupported: 'format', unreadable: 'unreadable', too_large: 'size', required: 'format' };

/**
 * S-06 mode "Foto" (UX spec MVP 3 §3.3, US-050): pick a receipt or a transfer/QRIS
 * screenshot, add an optional caption (`bensin`), and "Baca foto" sends the shrunk photo
 * to parseEntryPhoto. Nothing is saved here; the reading goes back to the entry sheet:
 * drafts to the form, or, when nothing was read, the text for the text mode.
 */
export function PhotoEntryPanel({ householdId, onRead, onWriteInstead }: {
  householdId: string;
  /** A reading with drafts (kind payment or receipt, or a caption with its own amount). */
  onRead: (reading: PhotoReading) => void;
  /** Opens the text mode with this text (nothing read, or the reader is off). */
  onWriteInstead: (text: string) => void;
}) {
  const t = useTranslations('capture.photo');
  const te = useTranslations('errors');
  const parse = useParsePhoto(householdId);
  const input = useRef<HTMLInputElement>(null);
  const [file, setFile] = useState<File | null>(null);
  const [preview, setPreview] = useState<string | null>(null);
  const [caption, setCaption] = useState('');
  const [preparing, setPreparing] = useState(false);
  const [error, setError] = useState<{ text: string; fallback: string | null } | null>(null);

  useEffect(() => {
    if (!file) return setPreview(null); // eslint-disable-line react-hooks/set-state-in-effect -- the preview follows the picked file
    const url = URL.createObjectURL(file);
    setPreview(url);
    return () => URL.revokeObjectURL(url);
  }, [file]);

  const pick = (f: File | null) => {
    setError(null);
    setFile(f);
  };

  const read = async () => {
    setError(null);
    if (!file) return setError({ text: t('pickFirst'), fallback: null });
    if (caption.length > MAX_CAPTION) return setError({ text: t('captionTooLong'), fallback: null });
    let image: Blob;
    setPreparing(true);
    try {
      image = await preparePhoto(file);
    } catch (err) {
      return setError({ text: t(`errors.${err instanceof PhotoImageError ? err.problem : 'unreadable'}`), fallback: null });
    } finally {
      setPreparing(false);
    }
    parse.mutate({ image, name: file.name, caption }, {
      onSuccess: (r) => {
        if (r.drafts.length > 0) return onRead(r);
        setError({ text: t('nothingRead'), fallback: fallbackText(caption, r.ocr_text) });
      },
      onError: (err) => {
        if (err instanceof ApiError && err.code === 'ocr_unavailable') return setError({ text: t('unavailable'), fallback: caption.trim() });
        const field = err instanceof ApiError ? err.fields?.find((f) => f.field === 'image') : undefined;
        if (field) return setError({ text: t(`errors.${imageProblem[field.code] ?? 'unreadable'}`), fallback: null });
        const code = err instanceof ApiError ? err.code : 'unknown';
        setError({ text: te.has(code) ? te(code) : te('unknown'), fallback: null });
      },
    });
  };

  const busy = preparing || parse.isPending;
  return (
    <div className="grid gap-4">
      <div className="grid gap-2">
        <span className="text-label text-text">{t('label')}</span>
        <input ref={input} id="e-photo" type="file" accept={PHOTO_ACCEPT} className="sr-only" aria-label={t('pick')}
          onChange={(e) => pick(e.target.files?.[0] ?? null)} />
        {preview ? (
          <div className="flex items-start gap-3">
            {/* eslint-disable-next-line @next/next/no-img-element -- a local object URL, not an optimizable asset */}
            <img src={preview} alt={t('previewAlt')} className="max-h-40 w-auto max-w-[60%] rounded-sm border border-border object-contain" />
            <div className="grid gap-1">
              <span className="break-all text-caption text-text-muted">{file?.name}</span>
              <Button type="button" size="sm" variant="secondary" onClick={() => input.current?.click()}>{t('change')}</Button>
            </div>
          </div>
        ) : (
          <button type="button" onClick={() => input.current?.click()}
            className="flex min-h-28 flex-col items-center justify-center gap-1 rounded-sm border-2 border-dashed border-border bg-surface-muted px-4 text-body-sm text-text-muted hover:border-primary focus-visible:outline-2 focus-visible:outline-focus-ring">
            <span className="font-semibold text-primary-text">{t('pick')}</span>
            <span className="text-caption">{t('pickHelp')}</span>
          </button>
        )}
      </div>
      <div className="grid gap-1.5">
        <label htmlFor="e-photo-caption" className="text-label text-text">{t('caption')}</label>
        <textarea
          id="e-photo-caption"
          rows={2}
          value={caption}
          maxLength={MAX_CAPTION}
          onChange={(e) => setCaption(e.target.value)}
          placeholder={t('captionPlaceholder')}
          aria-describedby="e-photo-caption-help"
          className="w-full rounded-[var(--lb-control-radius)] border-[length:var(--lb-control-border-width)] border-[var(--lb-control-border-color)] bg-[var(--lb-control-bg)] px-[var(--lb-control-padding-x)] py-2 text-body-sm text-text focus:border-[var(--lb-control-border-color-focus)] focus:outline-none"
        />
        <span id="e-photo-caption-help" className="text-caption text-text-muted">{t('captionHelp')}</span>
      </div>
      {error ? (
        <div className="grid gap-2">
          <Notice tone={error.fallback !== null ? 'warning' : 'danger'}>{error.text}</Notice>
          {error.fallback !== null ? (
            <Button type="button" size="sm" variant="secondary" className="w-fit" onClick={() => onWriteInstead(error.fallback ?? '')}>{t('writeInstead')}</Button>
          ) : null}
        </div>
      ) : null}
      <div className="flex items-center justify-between gap-3 border-t border-border pt-3">
        <span className="text-caption text-text-muted">{t('notStored')}</span>
        <Button type="button" onClick={() => void read()} disabled={busy}>{busy ? t('reading') : t('read')}</Button>
      </div>
    </div>
  );
}
