# DOC-02-02-03 | Password Management
**Document ID:** DOC-02-02-03 | **Pillar:** 02 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10

## PIN Policy (Marketplace Users)
6-digit numeric PIN with strict rules (see `DOC-08-04-02`).  
Stored: bcrypt hash, cost 12, in `users.password_hash`.

## Admin Password Policy
8+ characters, uppercase + lowercase + digit.  
Stored: bcrypt hash, cost 12.

## Change Password Flow
1. Verify current password
2. Validate new PIN/password against policy
3. Hash new password with bcrypt
4. Update `users.password_hash`
5. Revoke all existing refresh token families via `RevokeAllUserSessions`
6. User must log in again on all devices

## Recovery
See `ACCOUNT_RECOVERY.md` for forgot-password and emergency recovery flows.

## Security Notes
- Password never logged (not even masked)
- `RandomPassword()` uses `crypto/rand` — panics on entropy failure (intentional CWE-338 prevention)
- bcrypt cost 12 ≈ 400ms per hash — brute force infeasible
