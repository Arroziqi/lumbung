import { describe, expect, it } from 'vitest';
import { remaining } from './telegram';

describe('link code countdown (SRS-CHN-002: 10 minutes)', () => {
  const now = Date.parse('2026-12-02T05:00:00Z');
  it('counts whole seconds down to zero', () => {
    expect(remaining('2026-12-02T05:10:00Z', now, now)).toBe(600);
    expect(remaining('2026-12-02T05:10:00Z', now, now + 599_500)).toBe(1);
    expect(remaining('2026-12-02T05:10:00Z', now, now + 601_000)).toBe(0);
  });
  it('never shows more than 10 minutes when the browser clock is behind', () => {
    expect(remaining('2026-12-02T05:10:03Z', now, now)).toBe(600);
    expect(remaining('2026-12-02T05:10:03Z', now, now + 60_000)).toBe(540);
  });
  it('follows the server when the browser clock is ahead', () => {
    expect(remaining('2026-12-02T05:09:00Z', now, now)).toBe(540);
  });
});
