# Account Deletion

**Document ID:** 02/05/ACCOUNT_DELETION  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIAL

## Deletion Types

HUNTIQ supports two paths for account deletion:

1. **User-initiated deletion:** The user requests their own account be deleted.
2. **Admin-initiated deletion:** An admin deletes an account as part of a fraud investigation or compliance action.

## User-Initiated Deletion

**Status:** PARTIAL — The basic deletion request flow is designed but may not be fully implemented in all edge cases.

**Endpoint:** `DELETE /api/user/account`  
**Auth required:** Yes (valid access token + OTP confirmation)

### Process

1. User navigates to account settings and selects "Delete Account."
2. Frontend requests OTP confirmation to authenticate the deletion intent.
3. User submits OTP.
4. Backend verifies OTP and marks the account for deletion.
5. A 14-day cooling-off period begins. During this period:
   - All listings are paused (not deleted yet)
   - The user cannot log in
   - The user can cancel the deletion request by contacting support
6. After 14 days: account and associated data are soft-deleted (archived, not physically removed immediately).
7. Physical data deletion follows the data retention policy (Pillar 09 and Pillar 08).

### Pre-Deletion Checks

Before processing deletion, the backend checks:
- No pending transactions (open leads that might result in commission events)
- No unresolved disputes
- Wallet balance: if non-zero, user must withdraw or forfeit the balance before deletion

### What Gets Deleted

- User record (soft-deleted, `is_deleted = true`)
- Profile photo (removed from media storage)
- Personal identifying information anonymized after the retention period
- Login sessions revoked immediately

### What Is Retained

- Transaction records (retained for financial audit and legal purposes)
- Anonymized listing history (listing exists without PII linking to the deleted user)
- Appeal and dispute records (retained for governance purposes)

## Admin-Initiated Deletion

An admin with the security sub-role or super admin can delete accounts for:
- Confirmed bot/spam accounts
- Accounts associated with serious criminal activity (legal requirement)
- Duplicate accounts created by suspended users

Admin-initiated deletion bypasses the cooling-off period and is recorded in the audit log with the admin identity and stated reason.

## Data Retention After Deletion

Personal data subject to deletion:
- Name: anonymized to `[Deleted User]`
- Phone: removed or hashed to a non-recoverable form
- Email: removed
- Profile photo: deleted from storage

Data retained permanently:
- Financial transaction records
- Commission event records
- Moderation action records (without PII linkage)

See `08_SECURITY_AND_COMPLIANCE/10_COMPLIANCE_AND_ASSURANCE/DATA_RETENTION_AND_DELETION.md` for the full retention policy.
