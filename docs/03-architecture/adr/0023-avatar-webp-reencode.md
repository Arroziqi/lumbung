---
id: ADR-0023
title: Amend ADR-0016 — pure-Go WebP decode and lossless re-encode for profile photos
status: Proposed
date: 2026-12-01
deciders: [Product Owner, Tech Lead]
---

# ADR-0023: Amend ADR-0016 — pure-Go WebP decode and lossless re-encode for profile photos

## Context
ADR-0016 and SRS-PRF-003 require the API to accept only `image/webp`, exactly 256×256 and
≤ 200 KB, and to **re-encode** the image so metadata (EXIF/GPS) is removed. The table
`identity.user_avatars` only allows `content_type = 'image/webp'` and
`octet_length(bytes) <= 204800` (database schema 1.3.0).

- The Go standard library cannot read or write WebP.
- The API image is distroless static and built with `CGO_ENABLED=0` (ADR-0018), so C
  libraries such as libwebp cannot be linked.
- ADR-0016 expected 10–40 KB files, which assumes a lossy encoder on the server. It did
  not name a library.

A second need appears with the same requirement: SRS-PRF-004 lets a user read the photo
of anyone who **shares a household** with them. Identity owns the photo, but household
owns memberships. Identity has consumed no other module so far.

The Product Owner chose the library option below on 2026-12-01. A spike measured the
sizes (see Consequences).

## Decision
1. **Decode** with `golang.org/x/image/webp` (pure Go; reads lossy VP8, lossless VP8L
   and the extended VP8X container):
   - Read the header first (`DecodeConfig`). Reject anything that is not exactly
     256×256 before the full decode.
   - The HTTP body is read with a hard limit of 200 KB (204 800 bytes). A larger body is
     rejected unread.
2. **Flatten and re-encode**:
   - Draw the decoded image onto an opaque white 256×256 canvas, which drops alpha.
   - Encode it **lossless** (VP8L, simple container, no VP8X) with
     `github.com/HugoSmits86/nativewebp` at its default compression level. This is a
     pure-Go encoder.
   - The output carries no EXIF, ICC or XMP chunks.
   - An opaque 256×256 image never exceeds 197 600 bytes after this re-encode, so it
     always fits the 204 800-byte column check. If the encoder ever produces more, the
     upload fails with 422, so no oversized row is ever written.
3. **ETag** is the hex SHA-256 of the stored bytes (first 16 characters). `avatar_url`
   is `/api/v1/users/{id}/avatar?v=<etag>`.
4. **Peer check through a household contract:**
   - Household exposes `household.Peers.ShareHousehold(ctx, a, b) (bool, error)`.
     It is true when both users are active members of at least one common household.
   - Identity depends on an interface of the same shape declared in its own
     `contract.go` (`identity.HouseholdPeers`). `internal/bootstrap` wires the two late,
     because household is constructed after identity.
   - The call is a read-only query. Neither module calls the other while it is serving
     a call from it, so there is no recursion.
   - Serving a photo to anyone else answers 404 (SRS-PRF-004).

## Options considered
| Option | Pros | Cons |
| ------ | ---- | ---- |
| **`x/image/webp` + `nativewebp` lossless (chosen)** | Pure Go, works with CGO off and distroless; small dependencies; strips metadata by construction | Lossless output is 60–200 KB instead of 10–40 KB; no lossy encoder |
| `gen2brain/webp` (libwebp compiled to WASM, run by wazero) | Lossy q≈85, 10–40 KB as ADR-0016 expected | Adds a WASM runtime and several MB to the binary; slower cold start on the free host |
| `chai2010/webp` (cgo + libwebp) | Mature, lossy and lossless | Needs CGO and a C toolchain; breaks the static distroless image (ADR-0018) |
| Store the client's bytes after a header check only | No new dependency | Does not remove metadata; violates SRS-PRF-003 |
| Re-encode to JPEG/PNG with the standard library | No new dependency | Violates the `image/webp` rule (SRS-PRF-003, schema check, contract) |

## Consequences
**Positive**
- The image stays static and cgo-free.
- Metadata is always removed. Lossless re-encoding of an image the browser already
  compressed adds no further quality loss.

**Negative**
- Stored photos are larger than ADR-0016 assumed. The 2026-12-01 spike measured:
  - a photo-like 256×256 image: about 117 KB;
  - the worst case, uniform random noise: 197 596 bytes.
  For a household of a few users this is still negligible; ADR-0016's revisit trigger
  (table > 50 MB) still applies.
- Each upload costs about 50 ms of CPU to re-encode.
- Transparency is not kept; transparent areas become white.
- Identity now consumes one household contract (`Peers`). The module map and the
  identity charter list it.

**Docs to update in the same change**
- Tech radar (two backend rows).
- ADR index.
- Identity README charter.
- Household README charter (new public contract).

## Revisit when
- Stored photos approach the 200 KB check in practice.
- A pure-Go lossy WebP encoder becomes available.
- Larger images (for example receipt photos) are needed. That case needs object storage
  anyway (ADR-0016).
