'use client';

import { cn } from '@/shared/lib/cn';
import { formatIDR } from '@/shared/lib/money';
import type { CategorySpending } from '../api/monthly';
import { formatPercent } from '../model/format';

/** Categories as a bar list, largest first, each with amount and percent (SRS-RPT-005). */
export function CategoryBars({ rows, empty }: { rows: CategorySpending[]; empty: string }) {
  if (rows.length === 0) return <p className="text-body-sm text-text-muted">{empty}</p>;
  const max = rows[0]?.amount ?? 0;
  return (
    <ul className="grid gap-3">
      {rows.map((r) => (
        <li key={r.category.id} className="grid gap-1">
          <div className="flex items-center justify-between gap-2 text-body-sm">
            <span className="flex min-w-0 items-center gap-2 text-text">
              <i className={cn('inline-block size-2.5 shrink-0 rounded-full', r.category.color ? '' : 'bg-text-muted')} style={r.category.color ? { backgroundColor: r.category.color } : undefined} aria-hidden="true" />
              <span className="truncate">{r.category.name}</span>
            </span>
            <span className="shrink-0 tabular-nums text-text">
              {formatIDR(r.amount)} <span className="text-caption text-text-muted">{formatPercent(r.percent)}%</span>
            </span>
          </div>
          <span className="block h-1.5 overflow-hidden rounded-full bg-surface-muted" aria-hidden="true">
            <span className="block h-full rounded-full bg-chart-actual" style={{ width: `${max > 0 ? Math.max(2, (r.amount * 100) / max) : 0}%` }} />
          </span>
        </li>
      ))}
    </ul>
  );
}
