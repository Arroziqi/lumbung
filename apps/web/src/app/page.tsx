import { useTranslations } from 'next-intl';
import { BRAND } from '@/shared/config';
import { ApiStatus } from '@/shared/ui/api-status';
import { LogoMark } from '@/shared/ui/logo';

// Phase 2 placeholder home: proves tokens, i18n, React Query and the API proxy work.
// Replaced by the auth flow (step 2.6) and the app shell (M1).
export default function HomePage() {
  const t = useTranslations('app');
  return (
    <main className="grid min-h-dvh place-items-center bg-bg p-6">
      <section className="grid w-full max-w-sm gap-5 rounded-md border border-border bg-surface p-6 shadow-1">
        <div className="flex items-center gap-3">
          <LogoMark size={40} />
          <h1 className="text-title text-text">{BRAND}</h1>
        </div>
        <p className="text-body text-text-muted">{t('tagline')}</p>
        <ApiStatus />
        <p className="text-caption text-text-muted">{t('foundation')}</p>
      </section>
    </main>
  );
}
