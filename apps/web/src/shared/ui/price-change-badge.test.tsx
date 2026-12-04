import { render, screen } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { describe, expect, it } from 'vitest';
import messages from '@/shared/i18n/messages/id-ID.json';
import { PriceChangeBadge } from './price-change-badge';

describe('PriceChangeBadge (UX spec MVP 2 §3.5)', () => {
  const wrap = (ui: React.ReactNode) => render(<NextIntlClientProvider locale="id-ID" messages={messages}>{ui}</NextIntlClientProvider>);

  it('AC-037-5: a drop with one more changed item reads ↓2k +1 and names the details', () => {
    wrap(<PriceChangeBadge change={-2000} extra={1} detail="Telur: Turun Rp2.000 dari Rp28.000 (20 Nov) · Le Mineral: Naik Rp1.000 dari Rp25.000 (12 Nov)" />);
    const badge = screen.getByRole('img', { name: /^Telur: Turun Rp2\.000/ });
    expect(badge.textContent).toContain('↓2k');
    expect(badge.textContent).toContain('+1');
  });
  it('a rise reads ↑ with the compact amount and no "+N" alone', () => {
    wrap(<PriceChangeBadge change={1500} detail="Naik Rp1.500 dari Rp25.000 (12 Nov)" />);
    const badge = screen.getByRole('img', { name: 'Naik Rp1.500 dari Rp25.000 (12 Nov)' });
    expect(badge.textContent).toBe('↑1,5k');
  });
});
