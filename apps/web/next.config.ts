import type { NextConfig } from 'next';
import createNextIntlPlugin from 'next-intl/plugin';

// The browser only talks to the web origin; /api/v1/* is proxied to the Go API
// (ADR-0009, ADR-0013). Local default: http://localhost:8080.
const apiOrigin = process.env.API_ORIGIN ?? 'http://localhost:8080';

const nextConfig: NextConfig = {
  reactStrictMode: true,
  poweredByHeader: false,
  async rewrites() {
    return [
      { source: '/api/v1/:path*', destination: `${apiOrigin}/api/v1/:path*` },
      // Readiness probe used by the status indicator (not part of the public API).
      { source: '/api/health', destination: `${apiOrigin}/readyz` },
    ];
  },
  async headers() {
    return [
      {
        source: '/:path*',
        headers: [
          { key: 'X-Content-Type-Options', value: 'nosniff' },
          { key: 'Referrer-Policy', value: 'strict-origin-when-cross-origin' },
        ],
      },
    ];
  },
};

export default createNextIntlPlugin('./src/i18n/request.ts')(nextConfig);
