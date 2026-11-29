# notification module

> Module charter (backend architecture §2.2). Keep it current; it is the "service card"
> used if this module is ever extracted into its own service.

| Item | Value |
| ---- | ----- |
| Purpose | Send outgoing email (password reset now; invitations in M1). |
| Owned schema / tables | none |
| Public contract | none (reacts to events only) |
| Published events | none |
| Consumed contracts / events | `identity.PasswordResetRequested.v1` (after commit) |
| Invariants | Templates in Bahasa Indonesia; no secret except the action link (SRS-NTF-002). The reset link `{WEB_BASE_URL}/reset-password#t=<token>` is never logged (SRS-AUTH-012). Sending is asynchronous with 3 attempts; failures are logged without the link (SRS-NTF-003). |
| Requirements | SRS-NTF-001..003, US-022 |
| Config | `SMTP_URL` (`smtp://[user:pass@]host:port`; empty = email disabled, a warning is logged), `MAIL_FROM`, `WEB_BASE_URL` |
