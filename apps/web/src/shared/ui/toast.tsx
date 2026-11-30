'use client';

import { useEffect } from 'react';

/**
 * Short confirmation at the bottom of the screen (UX spec §3.2 "after save"). It is a
 * live region, so screen readers announce it; it closes itself after `ms`.
 */
export function Toast({ message, onClose, ms = 5000 }: { message: string | null; onClose: () => void; ms?: number }) {
  useEffect(() => {
    if (!message) return;
    const id = window.setTimeout(onClose, ms);
    return () => window.clearTimeout(id);
  }, [message, ms, onClose]);
  return (
    <div role="status" aria-live="polite" className="pointer-events-none fixed inset-x-0 bottom-4 z-50 flex justify-center px-4">
      {message ? (
        <div className="pointer-events-auto rounded-md bg-text px-4 py-3 text-body-sm font-semibold text-surface shadow-1">{message}</div>
      ) : null}
    </div>
  );
}
