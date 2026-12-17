# Account Recovery and Reactivation

**Document ID:** 02/05/ACCOUNT_RECOVERY_AND_REACTIVATION  
**Pillar:** 02 — User Identity and Access Management  
**Status:** IMPLEMENTED

## Recovery vs. Reactivation

**Recovery** refers to restoring access to an account where the user has lost credentials (forgotten password, lost phone). See `02_AUTHENTICATION/ACCOUNT_RECOVERY.md` for credential recovery.

**Reactivation** refers to restoring an account that has been suspended or restricted due to a policy or security event. This document covers reactivation.

## Reactivation After Suspension

### Appeal Submission

A suspended user can submit an appeal via the designated appeal endpoint. The appeal must include:
- The user's account phone number or account ID
- A written explanation responding to the stated suspension reason
- Any supporting information the user wishes to provide

**Endpoint:** `POST /api/appeals` (accessible without authentication)

### Appeal Review

The appeal is routed to the governance portal queue. A governance sub-role admin reviews:
1. The original suspension reason and evidence
2. The user's appeal response
3. Any additional investigation context from the security team

**Review timeline:** Recommended within 72 hours of appeal submission.

### Reactivation Decision

If the appeal is upheld:
1. Admin marks the suspension as resolved with reason `appeal_upheld`.
2. Account status is set to `ACTIVE`.
3. Paused listings are reactivated.
4. The user is notified via SMS.
5. The reactivation and reason are recorded in the audit log.

If the appeal is denied:
1. Admin records the denial reason.
2. User is notified via SMS.
3. If this is a repeated violation, the admin may escalate to a permanent ban.

### Reactivation After Phone Block

If only the phone was blocked (OTP abuse) and the account was not fully suspended:
1. Admin reviews the abuse logs.
2. If the block appears to be due to legitimate user error (not an attack): admin unblocks via `backend/internal/handler/admin_sub_security_handler.go`.
3. User is notified and can retry OTP verification.

### Automatic Reactivation

For automated temporary blocks (e.g., temporary login lockout after too many wrong passwords), the system automatically lifts the block after a cooling-off period (configurable, default 1 hour). This does not require admin action.

## Dormant Account Reactivation

**Status:** NOT_IMPLEMENTED — There is currently no defined policy for reactivating accounts that have been dormant (no activity for a long period). Dormant accounts remain in ACTIVE status unless a cleanup policy is defined.

Future recommendation: Implement a dormant account notice → confirmation flow after X months of inactivity, with admin-configurable thresholds.
