import type { ReactNode } from 'react';
import { cn } from '@/shared/lib/cn';

const tones = {
  danger: 'bg-danger-soft text-danger-text',
  info: 'bg-info-soft text-info-text',
  success: 'bg-primary-soft text-primary-text',
  warning: 'bg-warning-soft text-warning-text',
} as const;

/** Inline message (design system notice). role=alert for errors so they are announced. */
export function Notice({ tone, children }: { tone: keyof typeof tones; children: ReactNode }) {
  return (
    <div role={tone === 'danger' ? 'alert' : 'status'} className={cn('rounded-sm px-3 py-2 text-body-sm', tones[tone])}>
      {children}
    </div>
  );
}
