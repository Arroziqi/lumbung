# household module

> Module charter (backend architecture §2.2). Keep it current; it is the "service card"
> used if this module is ever extracted into its own service.

| Item | Value |
| ---- | ----- |
| Purpose | Households, their members and roles, and invitations; resolves who may act in a household. |
| Owned schema / tables | `household` — `households`, `members` (migration 0002); `invitations` later in M1 |
| Public contract (`contract.go`) | `Resolver` (= `auth.MembershipResolver`): active membership → `actor.Actor`; used with `auth.RequireMember` on every `/households/{householdId}/…` route |
| Published events (`events.go`) | `household.HouseholdCreated.v1` (published inside the create transaction; ledger subscribes sync-in-tx from M2); `household.MemberRemoved.v1` (after commit; no consumer yet) |
| Consumed contracts / events | `identity.UserDirectory` (member names and emails) |
| Invariants | Creator becomes owner in the same transaction (SRS-HH-002); name 2–150 chars, IANA timezone, default `Asia/Jakarta` (SRS-HH-001); non-members get 404, never 403 (SRS-HH-013); ≥ 1 active owner, checked after `SELECT … FOR UPDATE` on the owner rows and with the caller's role re-read under that lock (BR-013); removal is a soft delete (`removed_at`, `removed_by`) |
| Requirements | SRS-HH-001..014, US-003..US-008 |
| HTTP | `GET /me/households`, `POST /households`, `GET`/`PATCH /households/{householdId}`, `GET /households/{householdId}/members`, `PATCH`/`DELETE /households/{householdId}/members/{memberId}` (invitations later in M1) |
