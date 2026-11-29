import type { Metadata, Viewport } from 'next';
import { NextIntlClientProvider } from 'next-intl';
import { getLocale } from 'next-intl/server';
import type { ReactNode } from 'react';
import { BRAND } from '@/shared/config';
import { Providers } from './providers';
import './globals.css';

export const metadata: Metadata = { title: BRAND, description: 'Catat dan pantau pengeluaran rumah tangga.' };
export const viewport: Viewport = { width: 'device-width', initialScale: 1, themeColor: '#047860' };

export default async function RootLayout({ children }: { children: ReactNode }) {
  const locale = await getLocale();
  return (
    <html lang={locale}>
      <body>
        <NextIntlClientProvider>
          <Providers>{children}</Providers>
        </NextIntlClientProvider>
      </body>
    </html>
  );
}
