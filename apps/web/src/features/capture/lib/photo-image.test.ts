import { describe, expect, it } from 'vitest';
import { checkPhotoFile, fallbackText, fitSize, PHOTO_MAX_INPUT_BYTES } from './photo-image';

describe('photo entry image (SRS-PHO-005)', () => {
  it('accepts JPEG, PNG and WebP within the input limit', () => {
    expect(checkPhotoFile({ type: 'image/jpeg', size: 3_000_000 })).toBeNull();
    expect(checkPhotoFile({ type: 'image/png', size: 10 })).toBeNull();
    expect(checkPhotoFile({ type: 'image/webp', size: 10 })).toBeNull();
    expect(checkPhotoFile({ type: 'image/heic', size: 10 })).toBe('format');
    expect(checkPhotoFile({ type: '', size: 10 })).toBe('format');
    expect(checkPhotoFile({ type: 'image/jpeg', size: PHOTO_MAX_INPUT_BYTES + 1 })).toBe('size');
  });

  it('fits the longest side to 1600 px and never enlarges', () => {
    expect(fitSize(4000, 3000)).toEqual({ width: 1600, height: 1200 });
    expect(fitSize(1170, 2532)).toEqual({ width: 739, height: 1600 });
    expect(fitSize(800, 600)).toEqual({ width: 800, height: 600 });
    expect(fitSize(1600, 10)).toEqual({ width: 1600, height: 10 });
  });

  it('builds the text-mode fallback from the caption and the OCR text', () => {
    expect(fallbackText(' bensin ', 'SELAMAT PAGI\nfoto')).toBe('bensin\nSELAMAT PAGI\nfoto');
    expect(fallbackText('', 'abc')).toBe('abc');
    expect(fallbackText('', '')).toBe('');
  });
});
