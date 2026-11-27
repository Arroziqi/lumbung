# Lumbung brand assets

| File | Use |
| ---- | --- |
| `lumbung-mark.svg` | App icon, favicon, avatar-size placements (≥ 16 px). |
| `lumbung-logo.svg` | Horizontal logo (mark + wordmark) for login, sidebar, and documents. |

- **Mark:** a *lumbung* (traditional Indonesian rice barn): a curved steep roof on
  stilts, with a grain-shaped window, which stands for the household's reserve.
- **Colors:** the tile is `color.brand.700` (#047860) and the glyph is white.
  - On dark backgrounds, keep the tile as is; it reads well on `neutral.900`.
  - Monochrome version: use `currentColor` for the tile and cut out the glyph.
- **Clear space:** at least ¼ of the mark's width on every side.
- **Wordmark:** Inter Bold, letter-spacing −0.5, color `text` (theme-aware in the
  product).

The prototype inlines the same geometry (`design/prototype/js/icons.js` → `logoMark`).
Change it here first, then mirror it there.
