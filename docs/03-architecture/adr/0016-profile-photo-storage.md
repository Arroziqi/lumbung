---
id: ADR-0016
title: Profile photos stored as small images in PostgreSQL
status: Accepted
date: 2026-11-27
deciders: [Product Owner, Tech Lead]
---

# ADR-0016: Profile photos stored as small images in PostgreSQL

## Context
The Product Owner asked for profile photos instead of initials only. This is the first
user-uploaded binary in the system. Running cost must stay Rp0 with no credit card
(ADR-0013), and the API runs on Render Free with an ephemeral filesystem, so photos
cannot live on local disk.

## Decision
- **Client side (web):**
  - Accepts JPEG, PNG, or WebP, up to 5 MB.
  - Center-crops the image to a square.
  - Resizes to **256×256 WebP** (quality ≈ 0.85; typically 10–40 KB) before uploading.
- **API:** `PUT /me/avatar` with an `image/webp` body.
  - The server checks the content type, the dimensions (exactly 256×256), and the size
    (≤ 200 KB).
  - It re-encodes the image, which strips metadata such as EXIF/GPS.
- **Storage:** table `identity.user_avatars` (`user_id` PK, `content_type`, `bytes BYTEA`,
  `etag`, `updated_at`) in the identity schema. One row per user; replaced on upload,
  deleted on removal.
- **Serving:** `GET /users/{userId}/avatar` with `ETag` and
  `Cache-Control: private, max-age=86400`.
  - Readable by the user and by users who share a household with them.
  - Returns 404 when the user has no photo; the UI then shows initials.
  - `User.avatar_url` carries a version query (`?v=<etag>`) so caches refresh after a change.
- **Fallback:** initials on `primary-soft` (design system avatar atom).

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| **PostgreSQL BYTEA, small fixed size (chosen)** | Rp0, no new vendor, transactional, backups include it | Images take DB space (≈ 40 KB × users: negligible for a household) |
| Object storage (S3/R2/Supabase Storage) | Scales, CDN | New vendor and credentials; free tiers often need a card |
| Render disk | Simple | Ephemeral on the free plan: photos would be lost |
| Gravatar | No storage | Third-party tracking; doesn't fit Indonesian users without Gravatar accounts |

## Consequences
+ No new infrastructure; module boundary intact (identity owns the table).
− Not suitable for larger media (receipt photos, future MVPs). That case needs a new
  ADR for object storage.

## Revisit when
Any feature needs images larger than avatars (for example, photos of receipts), or the
avatar table passes 50 MB.
