'use client';

import { useEffect } from 'react';

export interface ToastAction {
  label: string;
  onClick: () => void;
}

/**
 * Short confirmation at the bottom of the screen (UX spec §3.2 "after save"; on phones above
 * the bottom bar and the floating "+ Catat", M6), with an
 * optional action such as "Batalkan". It is a live region, so screen readers announce
 * it; it closes itself after `ms`.
 */
export function Toast({ message, action, onClose, ms = 5000 }: { message: string | null; action?: ToastAction; onClose: () => void; ms?: number }) {
  useEffect(() => {
    if (!message) return;
    const id = window.setTimeout(onClose, ms);
    return () => window.clearTimeout(id);
  }, [message, ms, onClose]);
  return (
    <div role="status" aria-live="polite" className="pointer-events-none fixed inset-x-0 bottom-4 z-50 flex justify-center px-4 max-lg:bottom-[calc(var(--lb-nav-bottom-height)+env(safe-area-inset-bottom)+var(--lb-nav-fab-size)+1.5rem)]">
      {message ? (
        <div className="pointer-events-auto flex items-center gap-4 rounded-md bg-text px-4 py-3 text-body-sm font-semibold text-surface shadow-1">
          <span>{message}</span>
          {action ? (
            <button type="button" className="font-semibold text-primary-soft underline-offset-2 hover:underline" onClick={() => { action.onClick(); onClose(); }}>
              {action.label}
            </button>
          ) : null}
        </div>
      ) : null}
    </div>
  );
}
