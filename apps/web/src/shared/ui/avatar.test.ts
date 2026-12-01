import { describe, expect, it } from 'vitest';
import { initials } from './avatar';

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
