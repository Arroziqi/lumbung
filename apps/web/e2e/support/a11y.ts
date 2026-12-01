import AxeBuilder from '@axe-core/playwright';
import { expect, type Page } from '@playwright/test';

// Automated accessibility check (NFR-05 WCAG 2.1 AA, testing strategy §6.1, ADR-0024).
// axe-core runs in the page and reports the rules a machine can decide (contrast, names,
// labels, landmarks, ARIA). Keyboard order, focus visibility and screen-reader wording
// stay manual checks (e.g. MT-ID-28, MT-HH-09).

/** WCAG 2.0 and 2.1, levels A and AA: the NFR-05 target. */
const WCAG_AA = ['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa'];

/**
 * Scans the current page (or the part matched by `include`) and fails with a readable
 * list of every violation and the elements it hit. Call it after the screen has settled
 * (its heading or data visible), so loading skeletons are not what gets scanned.
 */
export async function expectAccessible(page: Page, screen: string, include?: string) {
  let builder = new AxeBuilder({ page }).withTags(WCAG_AA);
  if (include) builder = builder.include(include);
  const { violations } = await builder.analyze();
  const report = violations.map((v) =>
    [`[${v.impact}] ${v.id}: ${v.help}`, ...v.nodes.map((n) => `    ${n.target.join(' ')}  ${n.failureSummary?.replace(/\s+/g, ' ') ?? ''}`)].join('\n'),
  );
  // Soft: one run lists the violations of every screen, not only the first one.
  expect.soft(report, `${screen}: axe WCAG 2.1 AA violations`).toEqual([]);
}
