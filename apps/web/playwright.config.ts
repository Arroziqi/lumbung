import { defineConfig, devices } from '@playwright/test';

// E2E smoke (testing strategy §6/§8, ADR-0020). Playwright starts the Go API and the
// production web build itself, on their own ports, so a local `next dev` on 3000 or an
// API on 8080 is never touched. Every value can be overridden through the environment.
//
// Rate limits are in-process (SRS-AUTH-007): a fresh API per run starts at zero. The
// suite registers at most 2 users per project (4 per run) to stay under "register 5/h
// per IP"; keep that budget in mind when adding tests.
const webPort = Number(process.env.E2E_WEB_PORT ?? 3002);
const apiPort = Number(process.env.E2E_API_PORT ?? 8082);
const webURL = `http://localhost:${webPort}`;
const apiOrigin = `http://localhost:${apiPort}`;
const ci = Boolean(process.env.CI);

export default defineConfig({
  testDir: './e2e',
  fullyParallel: true,
  forbidOnly: ci,
  retries: ci ? 1 : 0,
  workers: ci ? 2 : undefined,
  timeout: 30_000,
  expect: { timeout: 10_000 },
  reporter: ci ? [['github'], ['html', { open: 'never' }]] : [['list'], ['html', { open: 'never' }]],
  use: {
    baseURL: webURL,
    locale: 'id-ID',
    timezoneId: 'Asia/Jakarta',
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
  // Viewports of testing strategy §6. Chromium only.
  projects: [
    { name: 'mobile', use: { ...devices['Desktop Chrome'], viewport: { width: 390, height: 844 }, hasTouch: true } },
    { name: 'desktop', use: { ...devices['Desktop Chrome'], viewport: { width: 1440, height: 900 } } },
  ],
  webServer: [
    {
      name: 'api',
      command: 'go run ./cmd/api',
      cwd: '../../services/api',
      url: `${apiOrigin}/readyz`,
      timeout: 180_000,
      reuseExistingServer: false,
      stdout: 'ignore',
      stderr: 'pipe',
      env: {
        ...process.env,
        APP_ENV: 'test',
        HTTP_ADDR: `127.0.0.1:${apiPort}`,
        DATABASE_URL: process.env.E2E_DATABASE_URL ?? 'postgres://localhost:5432/lumbung_e2e?sslmode=disable',
        WEB_BASE_URL: webURL,
        MIGRATE_ON_START: 'true',
        LOG_LEVEL: 'warn',
        SMTP_URL: process.env.E2E_SMTP_URL ?? 'smtp://localhost:1025',
        MAIL_FROM: 'lumbung@localhost',
        JWT_SIGNING_KEY_CURRENT: '',
        JWT_SIGNING_KEY_PREVIOUS: '',
        COOKIE_SECURE: 'true',
        TRUSTED_PROXY_HOPS: '0',
      },
    },
    {
      name: 'web',
      // The /api/v1 rewrite is fixed at build time, so the build must see API_ORIGIN.
      // CI builds in its own step and sets E2E_SKIP_BUILD=1.
      command: `${process.env.E2E_SKIP_BUILD ? '' : 'pnpm build && '}pnpm exec next start --port ${webPort}`,
      url: `${webURL}/login`,
      timeout: 240_000,
      reuseExistingServer: false,
      stdout: 'ignore',
      stderr: 'pipe',
      env: { ...process.env, API_ORIGIN: apiOrigin },
    },
  ],
});
