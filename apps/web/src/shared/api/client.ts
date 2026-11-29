import createClient from 'openapi-fetch';
import type { paths } from './schema';

/**
 * Typed API client generated from contracts/openapi/openapi.yaml (`pnpm gen:api`).
 * Same-origin: /api/v1 is proxied to the Go API by next.config rewrites.
 * Auth (access token + refresh) is added in step 2.6.
 */
export const api = createClient<paths>({ baseUrl: '/api/v1' });
