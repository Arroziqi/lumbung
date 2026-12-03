/** A link code lives 10 minutes (SRS-CHN-002). */
export const linkCodeSeconds = 600;

/**
 * Whole seconds left for a code, never negative: until the server's `expiresAt`, and at
 * most 10 minutes from when the browser received it, so a browser clock that runs behind
 * the server's never shows more than 10:00.
 */
export function remaining(expiresAt: string, receivedAt: number, now: number): number {
  const byServer = Math.ceil((Date.parse(expiresAt) - now) / 1000);
  const byBrowser = linkCodeSeconds - Math.floor((now - receivedAt) / 1000);
  return Math.max(0, Math.min(byServer, byBrowser));
}
