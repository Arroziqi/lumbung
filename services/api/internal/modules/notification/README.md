# notification module

> Module charter (backend architecture §2.2). Keep it current; it is the "service card"
> used if this module is ever extracted into its own service.

| Item | Value |
| ---- | ----- |
| Purpose | Send outgoing email: password reset and household invitations. |
| Owned schema / tables | none |
| Public contract | none (reacts to events only) |
| Published events | none |
| Consumed contracts / events | `identity.PasswordResetRequested.v1` (after commit); `household.InvitationCreated.v1` (after commit); `household.InvitationDelivery` (records a sent invitation email) |
| Invariants | Templates in Bahasa Indonesia; no secret except the action link (SRS-NTF-002). The reset link `{WEB_BASE_URL}/reset-password#t=<token>` is never logged (SRS-AUTH-012). Reset sending is asynchronous with 3 attempts; failures are logged without the link (SRS-NTF-003). Invitation sending is one attempt with a 5 s timeout right after commit (the owner sees `email_delivery`); success is recorded through `household.InvitationDelivery`, failure is logged with the invitation ID only and the owner resends (SRS-HH-011, AC-005-2). With `SMTP_URL` empty nothing is sent and nothing recorded. The SMTP adapter honours the context deadline. |
| Requirements | SRS-NTF-001..003, SRS-HH-011, US-005, US-022 |
| Config | `SMTP_URL` (`smtp://[user:pass@]host:port`; empty = email disabled, a warning is logged), `MAIL_FROM`, `WEB_BASE_URL` |
