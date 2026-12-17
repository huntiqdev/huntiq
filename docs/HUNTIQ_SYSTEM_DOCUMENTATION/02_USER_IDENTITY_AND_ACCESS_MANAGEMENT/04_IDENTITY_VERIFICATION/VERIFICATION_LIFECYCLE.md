# Verification Lifecycle

**Document ID:** 02/04/VERIFICATION_LIFECYCLE  
**Pillar:** 02 — User Identity and Access Management  
**Status:** IMPLEMENTED (L1); NOT_IMPLEMENTED (L2)

## Verification States

A HUNTIQ user's identity verification status moves through the following states:

```
UNVERIFIED → PHONE_PENDING → PHONE_VERIFIED → [ID_VERIFIED (future)]
                 ↓
           PHONE_BLOCKED (abuse) → Admin unblock → PHONE_PENDING
```

### UNVERIFIED
The user has registered (name, phone, password submitted) but has not completed OTP verification. Limited to no marketplace actions.

### PHONE_PENDING
The OTP has been sent; awaiting correct submission within the 5-minute window.

### PHONE_VERIFIED (L1)
Phone OTP successfully completed. Full access to marketplace features at the normal tier. This is the standard operating state for most users.

### ID_VERIFIED (L2 — Future)
National ID cross-check via Fayda completed successfully. Unlocks enhanced trust features.

**Current status:** This state is designed but not achievable because the Fayda integration is UNAVAILABLE.

### PHONE_BLOCKED
The phone has been blocked due to OTP abuse. The user cannot proceed with verification until an admin reviews and unblocks the number.

## Verification Data Stored

| Field | Type | Description |
|---|---|---|
| `phone_verified` | boolean | Has phone OTP been completed? |
| `phone_verified_at` | timestamp | When phone was verified |
| `id_verified` | boolean | Has national ID check passed? (future) |
| `id_verified_at` | timestamp | When ID was verified (future) |
| `verification_level` | enum | `none`, `phone`, `id` |

## Trust Score Impact

Verification level contributes to a user's trust signal:

| Level | Trust Display | Features Unlocked |
|---|---|---|
| None (unverified) | No badge | Browse only |
| L1 (phone verified) | "Phone Verified" badge | Full marketplace access |
| L2 (ID verified) | "Identity Verified" badge | Enhanced trust features (future) |

## Reverification Requirements

A user may need to re-verify in the following circumstances:
- Phone number changes (requires new phone OTP on new number)
- Account recovery after a security incident
- National ID re-check if ID details change (future)

Re-verification does not change the account's other data or history.
