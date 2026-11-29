import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { authFetch, getAccessToken, onSessionEnd, refreshSession, setAccessToken } from './session';

const json = (status: number, body: unknown) =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': 'application/json' } });

let fetchMock: ReturnType<typeof vi.fn>;

beforeEach(() => {
  setAccessToken(null);
  fetchMock = vi.fn();
  vi.stubGlobal('fetch', fetchMock);
});
afterEach(() => vi.unstubAllGlobals());

const isRefresh = (input: RequestInfo | URL) => String(input instanceof Request ? input.url : input).endsWith('/api/v1/auth/refresh');

describe('authFetch', () => {
  it('sends the access token as Bearer', async () => {
    setAccessToken('A1');
    fetchMock.mockResolvedValue(json(200, {}));
    await authFetch(new Request('http://localhost/api/v1/me'));
    expect((fetchMock.mock.calls[0]?.[0] as Request).headers.get('Authorization')).toBe('Bearer A1');
  });

  it('refreshes once on 401 and retries with the new token (AC-002-3)', async () => {
    setAccessToken('old');
    fetchMock.mockImplementation(async (input: RequestInfo | URL, init?: RequestInit) => {
      if (isRefresh(input)) {
        expect(new Headers(init?.headers).get('X-Requested-With')).toBe('pfa-web');
        return json(200, { access_token: 'new', user: { id: '1' } });
      }
      const auth = (input as Request).headers.get('Authorization');
      return auth === 'Bearer new' ? json(200, { ok: true }) : json(401, { code: 'unauthenticated', status: 401 });
    });
    const res = await authFetch(new Request('http://localhost/api/v1/me'));
    expect(res.status).toBe(200);
    expect(getAccessToken()).toBe('new');
    expect(fetchMock.mock.calls.filter(([i]) => isRefresh(i))).toHaveLength(1);
  });

  it('shares one refresh between concurrent requests (rotation reuse would revoke the session)', async () => {
    let refreshes = 0;
    fetchMock.mockImplementation(async (input: RequestInfo | URL) => {
      if (isRefresh(input)) {
        refreshes++;
        await new Promise((r) => setTimeout(r, 10));
        return json(200, { access_token: 'T' });
      }
      return (input as Request).headers.get('Authorization') === 'Bearer T' ? json(200, {}) : json(401, {});
    });
    const results = await Promise.all([1, 2, 3].map(() => authFetch(new Request('http://localhost/api/v1/me'))));
    expect(results.map((r) => r.status)).toEqual([200, 200, 200]);
    expect(refreshes).toBe(1);
  });

  it('ends the session when refresh fails (AC-002-4)', async () => {
    const ended = vi.fn();
    const off = onSessionEnd(ended);
    setAccessToken('old');
    fetchMock.mockImplementation(async (input: RequestInfo | URL) => (isRefresh(input) ? json(401, {}) : json(401, {})));
    const res = await authFetch(new Request('http://localhost/api/v1/me'));
    expect(res.status).toBe(401);
    expect(ended).toHaveBeenCalledOnce();
    expect(getAccessToken()).toBeNull();
    off();
  });

  it('does not refresh for auth endpoints (a wrong password is not an expired session)', async () => {
    fetchMock.mockResolvedValue(json(401, { code: 'invalid_credentials' }));
    await authFetch(new Request('http://localhost/api/v1/auth/login', { method: 'POST' }));
    expect(fetchMock).toHaveBeenCalledTimes(1);
  });

  it('refreshSession reports network failure as not ok', async () => {
    fetchMock.mockRejectedValue(new TypeError('offline'));
    expect(await refreshSession()).toEqual({ ok: false });
  });
});
