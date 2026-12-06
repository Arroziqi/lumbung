# Design (Phase 1) — design as code

Source of truth for the MVP 1 visual design (ADR-0014). **Accepted** by the Product
Owner on 2026-11-29 (end of Phase 1). Changes go through the `ui-design` skill.

| Path | What |
| ---- | ---- |
| `tokens/tokens.json` | Design tokens in three tiers: **core** (raw values) → **semantic** (roles; light/dark themes; text styles, layout, border, motion) → **component** (control, button, pill, badge, card, avatar, table, sheet, nav, chart, progress). Contrast ratios are recorded on the tokens. See `docs/07-design/design-system.md`. |
| `tokens/build.mjs` | Generates `prototype/styles/tokens.css` from `tokens.json` (no dependencies). Run it after every token change. |
| `brand/` | Lumbung logo mark and horizontal logo (SVG). |
| `prototype/` | Dependency-free clickable prototype of screens S-01..S-18. S-07 is withdrawn and merged into the S-06 entry form. The style guide is at `#/design-system`. **MVP 2 draft** (UX spec MVP 2): S-06 **Tulis atau tempel**, S-16 Telegram card, S-19 Impor, S-20 bot chat preview, price change badges on S-08/S-09/S-12 and the draft. **MVP 3** (UX spec MVP 3, M12.0): S-05 cards (Pemasukan & sisa, Perkiraan, Temuan), S-06 Pengeluaran · Pemasukan, S-21 Tren, S-22 Periode anggaran (on S-15), S-23..S-25 Dapur (Menu, Resep, Belanja with Rencana bulanan), S-26 Pengingat (on S-16), navigation with Dapur. |
| `prototype/styles/` | Atomic CSS layers: `tokens.css` (generated) → `base.css` (reset, text styles, utilities) → `atoms.css` → `molecules.css` → `organisms.css` → `templates.css`. `review.css` is prototype chrome only. |
| `prototype/js/parser.js` | Prototype entry parser for MVP 2 (SRS MVP 2 BR-014..BR-022, D2-13). Check: `node design/prototype/checks/parser.js -v` (PV-001..PV-031 must pass; prints accuracy on `contracts/fixtures/entry-corpus.jsonl`). PV-032..PV-039 and BR-029/BR-030 are implemented by the Go parser (M7.1, ADR-0025). |
| `prototype/js/screens-mvp2.js`, `app-mvp2.js` | MVP 2 screens and interactions, hooked into `screens.js` / `app.js`. |
| `prototype/js/screens-mvp3.js`, `app-mvp3.js` | MVP 3 screens, mock income, recipes, plans and reminders; forecast (BR-034), recipe cost (SRS-RES-002) and list ticking (BR-037) computed with their rules. |
| `prototype/js/lib.js` | Money/quantity parsing, BR-002 rounding, calendar, budget engine (same rules as `docs/04-domain/budget-engine.md`). |
| `prototype/js/data.js` | Mock household "Keluarga Ani". "Today" is fixed at Wed 25 Nov 2026. Ani has a sample illustrated photo; Budi shows initials. |
| `prototype/assets/avatars/` | Sample profile photo illustration. |
| `serve.mjs` | Tiny static server (serves `design/`; `/` redirects to the prototype). |

## Run it

```bash
node design/serve.mjs
```

Then open http://127.0.0.1:4173 (it redirects to `/prototype/`). Use the toolbar at the top to switch:
- **Layar:** jump to any screen S-01..S-18.
- **Ukuran:** phone frame (390 px) or desktop.
- **Tema:** light or dark.
- **Peran:** owner Ani or member Budi.
- **Keadaan:** normal, no budget, empty, loading, error / invalid link, server waking up.

Everything is interactive:
- **Ringkasan:** one insight chart, cumulative spending vs even budget pace, with a verdict line.
- **Entry form (+ Catat):** one sheet/dialog. Name and price get suggestion pills, category is a dropdown, the date has a calendar. Quantity/unit, extra items, and notes sit in collapsible sections. Price input accepts `10k`, `24.000`, `1,5jt`.
- **Transactions:** period filter with a custom date range (calendar), grouped by month and day.
- **Transactions:** edit and delete, with undo.
- **Budget changes:** preview of next week's targets.
- **Members:** invitations, role changes, removal.
- **Categories:** add and archive.
- **Reset data:** restores the seed.

## Checks

Golden vectors against the prototype engine (all must match `budget-engine.md` §7):

```bash
node -e 'const P=require("./design/prototype/js/lib.js");const a=()=>0;console.log(P.simulate({period:"2026-11",amount:2000000,createdOn:"2026-10-20"},"2026-10-20",a).map(s=>s.target).join(","))'
```

Expected output: `66667,466667,466667,466667,466666,66666` (TV-007).

Overflow and error scan: open the prototype, paste this into the browser console, and
expect `[]`.

```js
const hs=['#/login','#/register','#/invite','#/onboarding','#/overview','#/overview?quick','#/overview?text','#/overview?income','#/transactions','#/transactions/import','#/bot','#/budgets/2026-11','#/budgets/2026-12','#/reports/weekly','#/reports/monthly/2026-11','#/reports/trends','#/kitchen/menu','#/kitchen/recipes','#/kitchen/shopping','#/settings/members','#/settings/categories','#/settings/household','#/settings/profile','#/forgot-password','#/reset-password'];
const out=[];for(const vp of['mobile','desktop'])for(const s of['normal','empty','no-budget','error'])for(const h of hs){P.st.viewport=vp;P.st.state=s;P.st.sheet=null;location.hash=h;dispatchEvent(new HashChangeEvent('hashchange'));for(const el of document.querySelectorAll('#frame .content,#frame .auth,#frame .sheet'))if(el.scrollWidth>el.clientWidth+1)out.push([vp,s,h,el.className]);}
console.log(out);
```

## Mock data at a glance (Nov 2026)

| Segment | Target | Actual |
| ------- | ------ | ------ |
| 1 Nov | 66.667 | 50.000 |
| 2–8 Nov | 470.690 | 480.000 |
| 9–15 Nov | 467.728 | 520.000 |
| 16–22 Nov | 443.334 | 610.000 |
| 23–29 Nov (current) | 297.500 | 185.000 |
| 30 Nov | 42.500 | — |

The monthly budget is Rp2.000.000, of which Rp1.845.000 is spent (92,3%). October
ends over budget. December has no budget yet, so it shows the untracked state.
