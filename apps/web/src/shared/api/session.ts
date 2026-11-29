/**
 * Auth session state (frontend architecture §3, ADR-0009): the access token lives only in
 * memory; the refresh token is an HttpOnly cookie the browser sends to /api/v1/auth.
 * Concurrent refreshes share one request, because reusing a rotated refresh token
 * revokes the whole session (SRS-AUTH-005).
 */
let accessToken: string | null = null;
let inFlight: Promise<RefreshResult> | null = null;
const endListeners = new Set<() => void>();

export const CSRF_HEADER = { 'X-Requested-With': 'pfa-web' } as const;

export type RefreshResult = { ok: true; body: unknown } | { ok: false };

export function getAccessToken(): string | null {
  return accessToken;
}

export function setAccessToken(token: string | null): void {
  accessToken = token;
}

/** Called when the session can no longer be refreshed (e.g. to show the login page). */
export function onSessionEnd(fn: () => void): () => void {
  endListeners.add(fn);
  return () => endListeners.delete(fn);
}

export function endSession(): void {
  accessToken = null;
  endListeners.forEach((fn) => fn());
}

/** POST /auth/refresh once at a time; stores the new access token. */
export function refreshSession(): Promise<RefreshResult> {
  inFlight ??= (async (): Promise<RefreshResult> => {
    try {
      const res = await fetch('/api/v1/auth/refresh', { method: 'POST', headers: CSRF_HEADER, credentials: 'same-origin' });
      if (!res.ok) {
        accessToken = null;
        return { ok: false };
      }
      const body = (await res.json()) as { access_token: string };
      accessToken = body.access_token;
      return { ok: true, body };
    } catch {
      return { ok: false };
    } finally {
      inFlight = null;
    }
  })();
  return inFlight;
}

const isAuthEndpoint = (url: string) => new URL(url, 'http://x').pathname.startsWith('/api/v1/auth/');

function withToken(req: Request): Request {
  if (accessToken) req.headers.set('Authorization', `Bearer ${accessToken}`);
  return req;
}

/**
 * fetch for the API client: adds the Bearer token; on 401 refreshes once and retries the
 * request; if refreshing fails the session ends (AC-002-3, AC-002-4).
 */
export async function authFetch(input: Request): Promise<Response> {
  const retry = input.clone();
  const res = await fetch(withToken(input));
  if (res.status !== 401 || isAuthEndpoint(input.url)) return res;
  const refreshed = await refreshSession();
  if (!refreshed.ok) {
    endSession();
    return res;
  }
  return fetch(withToken(retry));
}
