import nextVitals from 'eslint-config-next/core-web-vitals';
import nextTs from 'eslint-config-next/typescript';
import boundaries from 'eslint-plugin-boundaries';

// Import rules (frontend architecture §2.2): app → features (public index) + shared;
// features → own files, shared, other features' index only; shared → shared only.
const config = [
  ...nextVitals,
  ...nextTs,
  { ignores: ['.next/**', 'node_modules/**', 'playwright-report/**', 'test-results/**', 'src/shared/api/schema.d.ts', 'next-env.d.ts'] },
  {
    files: ['src/**/*.{ts,tsx}'],
    plugins: { boundaries },
    settings: {
      'import/resolver': { typescript: { alwaysTryTypes: true } },
      'boundaries/include': ['src/**/*'],
      'boundaries/elements': [
        { type: 'app', pattern: 'src/app' },
        { type: 'i18n', pattern: 'src/i18n' },
        { type: 'feature', pattern: 'src/features/*', capture: ['feature'] },
        { type: 'shared', pattern: 'src/shared' },
      ],
      'boundaries/files': [{ pattern: 'src/features/*/index.ts', category: 'public' }],
    },
    rules: {
      'boundaries/dependencies': ['error', {
        default: 'disallow',
        policies: [
          { from: { element: { type: 'app' } }, allow: { to: { element: { types: ['app', 'i18n', 'shared'] } } } },
          { from: { element: { type: 'app' } }, allow: { to: { element: { type: 'feature' }, file: { categories: 'public' } } } },
          { from: { element: { type: 'i18n' } }, allow: { to: { element: { type: 'shared' } } } },
          { from: { element: { type: 'shared' } }, allow: { to: { element: { type: 'shared' } } } },
          { from: { element: { type: 'feature' } }, allow: { to: { element: { type: 'shared' } } } },
          { from: { element: { type: 'feature' } }, allow: { to: { element: { type: 'feature' }, file: { categories: 'public' } } } },
          {
            from: { element: { type: 'feature' } },
            allow: { to: { element: { type: 'feature', captured: { feature: '{{ from.element.captured.feature }}' } } } },
          },
        ],
      }],
      'no-restricted-syntax': ['error', {
        selector: "CallExpression[callee.property.name='toFixed']",
        message: 'Money is integer IDR: use formatIDR/parseIDR from shared/lib/money, never toFixed (ADR-0004).',
      }],
    },
  },
];

export default config;
