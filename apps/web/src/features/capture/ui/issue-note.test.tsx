import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { NextIntlClientProvider } from 'next-intl';
import { afterEach, describe, expect, it, vi } from 'vitest';
import messages from '@/shared/i18n/messages/id-ID.json';
import { PriceChangeBadge } from '@/shared/ui/price-change-badge';
import type { DraftIssue } from '../api/parse';
import { IssueNote } from './issue-note';

afterEach(cleanup);

const withIntl = (ui: React.ReactNode) => render(<NextIntlClientProvider locale="id-ID" messages={messages}>{ui}</NextIntlClientProvider>);
const issue = (p: Partial<DraftIssue>): DraftIssue => ({ code: 'missing_amount', item_index: 0, field: 'price', choices: [], text: null, amount: null, ...p });

describe('IssueNote (UX spec MVP 2 §3.1)', () => {
  it('offers amount choices and reports the pick', () => {
    const onFix = vi.fn();
    withIntl(<IssueNote issue={issue({ code: 'ambiguous_amount', choices: ['10000', '12000'] })} onFix={onFix} />);
    expect(screen.getByText('Ada beberapa harga. Pakai yang mana?')).toBeTruthy();
    fireEvent.click(screen.getByRole('button', { name: 'Pakai Rp12.000' }));
    expect(onFix).toHaveBeenCalledWith('12000');
  });
  it('names categories through the label function and dismisses guessed columns', () => {
    const onFix = vi.fn();
    withIntl(<IssueNote issue={issue({ code: 'unknown_category', item_index: null, field: 'category', text: 'b', choices: ['c1'] })} onFix={onFix} label={() => 'Belanja Dapur'} />);
    fireEvent.click(screen.getByRole('button', { name: 'Belanja Dapur' }));
    expect(onFix).toHaveBeenCalledWith('c1');
    withIntl(<IssueNote issue={issue({ code: 'columns_guessed', item_index: null, field: 'columns', choices: ['name', 'line_total'] })} onFix={onFix} />);
    expect(screen.getByText('Kolom ditebak: Nama barang · Total. Sudah benar?')).toBeTruthy();
    fireEvent.click(screen.getByRole('button', { name: 'Benar' }));
    expect(onFix).toHaveBeenLastCalledWith(null);
  });
  it('shows no buttons when the field itself is the fix', () => {
    withIntl(<IssueNote issue={issue({})} onFix={vi.fn()} />);
    expect(screen.queryByRole('button')).toBeNull();
  });
});

describe('PriceChangeBadge (BR-031)', () => {
  it('shows the arrow and compact amount, with the full text as its name', () => {
    withIntl(<PriceChangeBadge change={1000} detail="Naik Rp1.000 dari Rp25.000 (12 Nov)" />);
    const badge = screen.getByRole('img', { name: 'Naik Rp1.000 dari Rp25.000 (12 Nov)' });
    expect(badge.textContent).toContain('↑1k');
  });
  it('inside a link keeps the text for screen readers and counts the other items', () => {
    const { container } = withIntl(<PriceChangeBadge change={-2000} extra={1} detail="Telur: Turun Rp2.000" focusable={false} />);
    expect(container.textContent).toContain('↓2k');
    expect(container.textContent).toContain('+1');
    expect(container.querySelector('.sr-only')?.textContent).toBe('Telur: Turun Rp2.000');
    expect(container.querySelector('[tabindex]')).toBeNull();
  });
});
