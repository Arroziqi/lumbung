import { describe, expect, it } from 'vitest';
import { AVATAR_MAX_INPUT_BYTES, centerSquare, checkAvatarFile } from './avatar-image';

describe('checkAvatarFile (AC-023-3, SRS-PRF-002)', () => {
  it.each([
    ['image/jpeg', 3 * 1024 * 1024, null],
    ['image/png', 10, null],
    ['image/webp', AVATAR_MAX_INPUT_BYTES, null],
    ['image/gif', 10, 'format'],
    ['image/heic', 10, 'format'],
    ['', 10, 'format'],
    ['image/jpeg', AVATAR_MAX_INPUT_BYTES + 1, 'size'],
    ['image/jpeg', 7 * 1024 * 1024, 'size'],
  ])('%s, %d bytes → %s', (type, size, want) => {
    expect(checkAvatarFile({ type, size })).toBe(want);
  });
});

describe('centerSquare', () => {
  it('crops a landscape image to its middle', () => {
    expect(centerSquare(4000, 3000)).toEqual({ sx: 500, sy: 0, side: 3000 });
  });
  it('crops a portrait image to its middle', () => {
    expect(centerSquare(1080, 1921)).toEqual({ sx: 0, sy: 420, side: 1080 });
  });
  it('keeps a square image', () => {
    expect(centerSquare(256, 256)).toEqual({ sx: 0, sy: 0, side: 256 });
  });
});
