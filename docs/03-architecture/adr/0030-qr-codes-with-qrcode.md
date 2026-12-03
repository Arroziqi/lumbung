---
id: ADR-0030
title: QR code of the Telegram link drawn in the browser with the qrcode package
status: Accepted
date: 2026-12-03
deciders: [Product Owner, Tech Lead]
---

# ADR-0030: QR code of the Telegram link drawn in the browser with the qrcode package

## Context
SRS-CHN-003 asks the web app to show the Telegram link code as a deep link and as a QR
code of the same link, so a user who opens Profil on a laptop can scan it with the phone
that has Telegram (UX spec MVP 2 §3.2). The tech radar listed a browser QR library as
"Assess", to be chosen with S-16. Neither the Go standard library nor the browser has a
QR encoder.

## Decision
1. **`qrcode` 1.5.4** (npm, MIT, no network use) with `@types/qrcode` as a dev
   dependency, used only by `features/capture` (`ui/telegram-card.tsx`).
2. The card calls `QRCode.toDataURL(deepLink)` in the browser (error correction M,
   176 px, one module of quiet zone) and shows it as an `<img>` with an alt text. The
   image carries its own light background, so it scans in the dark theme too.
3. The code never leaves the browser for the QR: no QR service, no server rendering.

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| **`qrcode` in the browser (chosen)** | Widely used, MIT, small API, works offline | 24 transitive packages in the lockfile (its CLI parts are unused) |
| Render on the server in Go | One less web dependency | Needs a Go QR library instead (same ADR cost), plus an image endpoint |
| A hosted QR image service | No dependency | Sends the link code to a third party: unacceptable for a secret (BR-028) |
| Deep link only, no QR | No dependency | Fails SRS-CHN-003 and the laptop case |

## Consequences
+ SRS-CHN-003 is met with no server work and no third party.
− One more web dependency to update (`pnpm audit`, Dependabot as for the others).
− Docs updated: tech radar (QR row to Adopt), ADR index, delivery plan (M9.3).
