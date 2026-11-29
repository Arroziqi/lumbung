import createClient from 'openapi-fetch';
import type { paths } from './schema';
import { authFetch } from './session';

/**
 * Typed API client generated from contracts/openapi/openapi.yaml (`pnpm gen:api`).
 * Same-origin: /api/v1 is proxied to the Go API by next.config rewrites.
 * authFetch adds the access token and refreshes it once on 401 (see session.ts).
 */
export const api = createClient<paths>({ baseUrl: '/api/v1', fetch: authFetch });
