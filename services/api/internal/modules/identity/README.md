# identity module

> Module charter (backend architecture §2.2). Keep it current; it is the "service card"
> used if this module is ever extracted into its own service.

| Item | Value |
| ---- | ----- |
| Purpose | Accounts, login sessions and password reset. |
| Owned schema / tables | `identity`: `users`, `sessions`, `password_resets` (`user_avatars` arrives with US-023) |
| Public contract (`contract.go`) | `UserDirectory.GetUsers` (ID, email, full name, avatar URL of users by ID; used by household for members). Other modules get the caller from `platform/auth` (access token claims). |
| Published events (`events.go`) | `PasswordResetRequested.v1` (after commit; carries the plaintext token in memory only) |
| Consumed contracts / events | none |
| Invariants | Email unique case-insensitively (SRS-AUTH-002); Argon2id hashes (SRS-AUTH-003); refresh tokens and reset tokens stored only as SHA-256 (SRS-AUTH-005, 010); reuse of a rotated refresh token revokes its family; reset revokes all sessions in one transaction (SRS-AUTH-011). |
| Requirements | SRS-AUTH-001..012, SRS-PRF-001, US-001, US-002, US-022, US-023 (name; photo pending) |
| HTTP | `POST /auth/register`, `/auth/login`, `/auth/refresh`, `/auth/logout`, `/auth/password/forgot`, `/auth/password/reset`; `GET /me`, `PATCH /me` |
| Rate limits | register 5/h per IP; login 5/min per email+IP; reset request 3/h per email and 10/h per IP (in-process, `platform/ratelimit`) |
