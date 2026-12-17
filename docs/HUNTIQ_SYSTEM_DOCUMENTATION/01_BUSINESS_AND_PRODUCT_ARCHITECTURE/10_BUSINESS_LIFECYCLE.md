# DOC-01-10 | Business Lifecycle
**Document ID:** DOC-01-10 | **Pillar:** 01 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10

## Account Lifecycle
```
Register → OTP Verify → Active
Active → Upgrade Tier → Gold/Premium/Ultra
Active → Suspend (admin) → Inactive
Active → Ban (admin) → Banned
Active → Delete (not implemented) → N/A
Banned → Appeal → Active (if approved)
```

## Listing Lifecycle
```
Draft (not in DB) → Create → pending
pending → fee_paid → pending (admin review queue)
pending → admin approve → approved
pending → admin reject → rejected
approved → (listing_duration_days passes) → expired (hourly job)
approved → sold (seller declares) → sold
expired → reupload fee paid → pending (again)
```

## Membership Tier Lifecycle
```
normal (default) → payment → gold
gold → payment + KYC → premium
premium → payment + KYC → ultra
gold/premium/ultra → expires_at passes → normal
```

## Order Request Lifecycle
```
pending → contacted → accepted → completed
pending → declined
accepted → closed
any → cancelled (buyer cancels)
```

## Worker Intervals
- Listing expiry: every 1 hour (`StartExpiryJob`)
- Unverified user cleanup: 5-min startup delay, then periodic (`StartUnverifiedUserCleanup`)
- OTP cleanup: periodic (`StartOTPCleanup`)
- Commission confirm: every 1 hour (`StartCommissionConfirmJob`)
