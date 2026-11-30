import { test as base, type Browser, type TestInfo } from '@playwright/test';

// Per-test client IP (ADR-0020 §6, amended 2026-11-30). The E2E API trusts one proxy hop
// (TRUSTED_PROXY_HOPS=1) and the web proxy passes X-Forwarded-For through, so each test
// is its own client for the per-IP rate limits (register 5/h, invitations 10/h). The
// limits stay on; only the E2E environment trusts this header.

/** A stable address in TEST-NET-2 (RFC 5737) for one test run attempt. */
export function clientIP(info: TestInfo): string {
  let h = 0;
  for (const c of `${info.testId}:${info.retry}`) h = (h * 31 + c.charCodeAt(0)) >>> 0;
  return `198.51.${100 + (h % 100)}.${1 + ((h >>> 8) % 254)}`;
}

export const test = base.extend({
  // `provide` is Playwright's fixture callback (named so the React hooks lint rule ignores it).
  extraHTTPHeaders: async ({ extraHTTPHeaders }, provide, info) => {
    await provide({ ...extraHTTPHeaders, 'X-Forwarded-For': clientIP(info) });
  },
});

/** A second browser (another device or person) acting from the same test client IP. */
export function newDevice(browser: Browser, info: TestInfo) {
  return browser.newContext({ ...info.project.use, extraHTTPHeaders: { 'X-Forwarded-For': clientIP(info) } });
}

export { expect } from '@playwright/test';
