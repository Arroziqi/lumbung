# household module

> Module charter (backend architecture §2.2). Keep it current; it is the "service card"
> used if this module is ever extracted into its own service.

| Item | Value |
| ---- | ----- |
| Purpose | Households, their members and roles, and invitations; resolves who may act in a household. |
| Owned schema / tables | `household` — `households`, `members` (migration 0002), `invitations` (migration 0003) |
| Public contract (`contract.go`) | `Resolver` (= `auth.MembershipResolver`): active membership → `actor.Actor`; used with `auth.RequireMember` on every `/households/{householdId}/…` route. `InvitationDelivery.InvitationSent`: notification records a sent invitation email (`last_sent_at`). `Peers.ShareHousehold`: identity checks who may see a profile photo (ADR-0023). |
| Published events (`events.go`) | `household.HouseholdCreated.v1` (published inside the create transaction; ledger subscribes sync-in-tx from M2); `household.InvitationCreated.v1` (email invitations, on create and resend; after commit; notification sends the email); `household.MemberJoined.v1` and `household.MemberRemoved.v1` (after commit; no consumer yet) |
| Consumed contracts / events | `identity.UserDirectory` (member names and emails) |
| Invariants | Creator becomes owner in the same transaction (SRS-HH-002); name 2–150 chars, IANA timezone, default `Asia/Jakarta` (SRS-HH-001); non-members get 404, never 403 (SRS-HH-013); ≥ 1 active owner, checked after `SELECT … FOR UPDATE` on the owner rows and with the caller's role re-read under that lock (BR-013); removal is a soft delete (`removed_at`, `removed_by`); invitation tokens are 32 random bytes (base64url), stored only as SHA-256, single use under a row lock, 72 h default (1–168 h), invalid answers are one code `invitation_invalid` (SRS-HH-007, 008, BR-012); email invitations only for the invited address, case-insensitive (SRS-HH-009); ≤ 20 pending per household under a household row lock (SRS-HH-015) |
| Requirements | SRS-HH-001..014, US-003..US-008 |
| HTTP | `GET /me/households`, `POST /households`, `GET`/`PATCH /households/{householdId}`, `GET /households/{householdId}/members`, `PATCH`/`DELETE /households/{householdId}/members/{memberId}`, `GET`/`POST /households/{householdId}/invitations`, `DELETE /households/{householdId}/invitations/{invitationId}`, `POST /households/{householdId}/invitations/{invitationId}/resend`, `POST /invitations/preview` (public), `POST /invitations/accept` |
| Rate limits | invitation preview and accept: 10/h per IP each; resend: 3/h per invitation (in-process) |
| Config | `WEB_BASE_URL` (invitation links), `TRUSTED_PROXY_HOPS` (client IP) |
