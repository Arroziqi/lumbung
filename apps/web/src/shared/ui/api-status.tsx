'use client';

import { useQuery } from '@tanstack/react-query';
import { useTranslations } from 'next-intl';

/** Shows whether the API (and its database) is reachable through the same-origin proxy. */
export function ApiStatus() {
  const t = useTranslations('system');
  const { data, isPending } = useQuery({
    queryKey: ['system', 'health'],
    queryFn: async () => {
      const res = await fetch('/api/health', { cache: 'no-store' });
      return res.ok;
    },
    retry: false,
  });
  const label = isPending ? t('checking') : data ? t('apiReady') : t('apiDown');
  const tone = isPending ? 'bg-surface-muted text-text-muted' : data ? 'bg-primary-soft text-primary-text' : 'bg-warning-soft text-warning-text';
  return (
    <span role="status" className={`inline-flex items-center gap-2 rounded-full px-3 py-1 text-caption font-semibold ${tone}`}>
      <span aria-hidden="true" className="size-2 rounded-full bg-current" />
      {label}
    </span>
  );
}
