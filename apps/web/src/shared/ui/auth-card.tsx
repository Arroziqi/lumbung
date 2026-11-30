import type { ReactNode } from 'react';
import { BRAND } from '@/shared/config';
import { LogoMark } from '@/shared/ui/logo';

/** Public-screen frame (prototype authFrame: S-01, S-02, S-04, S-17, S-18). */
export function AuthCard({ title, lead, children }: { title: string; lead?: string; children?: ReactNode }) {
  return (
    <main className="grid min-h-dvh place-items-center bg-bg p-4 sm:p-6">
      <section className="grid w-full max-w-sm gap-5 rounded-md border border-border bg-surface p-6 shadow-1">
        <div className="flex items-center gap-3">
          <LogoMark size={40} />
          <span className="text-title text-text">{BRAND}</span>
        </div>
        <div className="grid gap-1">
          <h1 className="text-heading text-text">{title}</h1>
          {lead ? <p className="text-body text-text-muted">{lead}</p> : null}
        </div>
        {children}
      </section>
    </main>
  );
}
