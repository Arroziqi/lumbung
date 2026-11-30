'use client';

import { useTranslations } from 'next-intl';
import type { Household } from '../api/households';

/**
 * S-05 Ringkasan, empty state only (AC-003-1). Week card, pace chart and recent
 * transactions arrive with ledger (M2) and reporting (M4).
 */
export function OverviewEmpty({ household }: { household: Household }) {
  const t = useTranslations('household.overview');
  return (
    <>
      <div className="grid gap-1">
        <h1 className="text-heading text-text">{t('title')}</h1>
        <p className="text-body-sm text-text-muted">{household.name}</p>
      </div>
      <section className="grid justify-items-center gap-2 rounded-md border border-border bg-surface p-8 text-center shadow-1">
        <h2 className="text-title text-text">{t('emptyTitle')}</h2>
        <p className="max-w-sm text-body text-text-muted">{t('emptyLead')}</p>
      </section>
    </>
  );
}
