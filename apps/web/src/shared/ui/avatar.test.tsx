import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render } from '@testing-library/react';
import { StrictMode } from 'react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Avatar, initials } from './avatar';

// M6 audit: with the photo already cached (in-app navigation), StrictMode's
// mount → unmount → mount revoked the object URL that was still on screen, so the
// transaction detail showed a broken image. The URL now lives with the cached query.
describe('Avatar photo', () => {
  afterEach(() => vi.restoreAllMocks());

  it('keeps a cached photo URL across StrictMode remounts and revokes it only when the cache drops it', () => {
    const revoke = vi.fn();
    Object.defineProperty(URL, 'revokeObjectURL', { value: revoke, configurable: true });
    const client = new QueryClient();
    const src = '/api/v1/users/u1/avatar?v=abc';
    client.setQueryData(['avatar', src], 'blob:photo-1');

    const { container, unmount } = render(
      <QueryClientProvider client={client}>
        <StrictMode>
          <Avatar name="Ani Lestari" src={src} />
          <Avatar name="Ani Lestari" src={src} size="sm" />
        </StrictMode>
      </QueryClientProvider>,
    );
    const imgs = container.querySelectorAll('img[data-avatar="photo"]');
    expect(imgs).toHaveLength(2);
    imgs.forEach((img) => expect(img.getAttribute('src')).toBe('blob:photo-1'));
    unmount();
    expect(revoke).not.toHaveBeenCalled();

    client.removeQueries({ queryKey: ['avatar', src] });
    expect(revoke).toHaveBeenCalledWith('blob:photo-1');
  });

  it('shows initials without a photo', () => {
    const { container } = render(
      <QueryClientProvider client={new QueryClient()}>
        <Avatar name="Ani Lestari" />
      </QueryClientProvider>,
    );
    expect(container.querySelector('[data-avatar="initials"]')?.textContent).toBe('AL');
  });
});

describe('initials', () => {
  it.each([
    ['Ani Lestari', 'AL'],
    ['ani lestari putri', 'AP'],
    ['  Budi  ', 'B'],
    ['', ''],
  ])('%j → %j', (name, want) => {
    expect(initials(name)).toBe(want);
  });
});
