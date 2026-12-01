// The E2E date (testing strategy §6, ADR-0022). Playwright starts the API with
// TEST_CLOCK set to this instant (APP_ENV=test only): the server clock starts there and
// then runs in real time. Every browser context installs the same instant as its clock
// (e2e/support/test.ts), so "today" in the web app, in the API and in the specs agree.
//
// Default: Wednesday 18 November 2026, 10:00 WIB — in the third week of the month, so the
// month has closed weeks before and planned weeks after it (AC-011-4). Override with
// E2E_TEST_CLOCK (an RFC 3339 instant). Keep it hours away from midnight in Asia/Jakarta:
// browser clocks start at the instant when their context opens, while the server clock
// has been running since the API started, so they drift apart by the run's duration.
export const DEFAULT_TEST_CLOCK = '2026-11-18T10:00:00+07:00';

export const TEST_CLOCK = process.env.E2E_TEST_CLOCK || DEFAULT_TEST_CLOCK;

const ms = Date.parse(TEST_CLOCK);
if (Number.isNaN(ms) || !/^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}(:\d{2}(\.\d+)?)?(Z|[+-]\d{2}:\d{2})$/.test(TEST_CLOCK)) {
  throw new Error(`E2E_TEST_CLOCK must be an RFC 3339 instant with an offset, got "${TEST_CLOCK}"`);
}

/** The E2E date as epoch milliseconds. */
export const TEST_CLOCK_MS = ms;
