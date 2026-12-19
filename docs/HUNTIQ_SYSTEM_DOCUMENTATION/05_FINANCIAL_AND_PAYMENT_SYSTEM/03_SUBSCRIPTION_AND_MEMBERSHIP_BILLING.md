# Membership Billing and Entitlements
**Pillar:** 05 — Financial and Payment System  
**Source:** membership and payment services; migrations 011, 052, 053, 058, 074–076.  

**Review date:** 2026-12-18  
**Implementation status:** `PARTIALLY_IMPLEMENTED`

## Membership levels

The product exposes Normal, Gold, Premium, and Ultra tiers. Current tier values, server-side eligibility, prices, durations, and entitlements are owned by membership/payment services and database configuration. Do not assume fixed monthly/annual offerings or a JWT claim is the authoritative current entitlement unless the route/service confirms it.

## Upgrade flow

1. The authenticated user reads plans and current entitlements.
2. The server validates role, current tier, target tier, sequence rules, identity requirements, and authoritative price.
3. The payment or upgrade request is recorded.
4. Development simulator decisions are test-only. A user-entered reference is an investigation claim.
5. A production entitlement changes only after independently verified payment or a separate authorized entitlement action.

The current Telebirr and CBE adapters fail closed. The payment-reference investigation workflow does not connect directly to a provider and has not been verified against a live database. Genuine automatic billing or recurring charges were not established by this audit.

## Data and operational limits

Membership, upgrade, identity, payment order, and entitlement records are separate concepts. A stored tier is an application entitlement; it does not establish that money settled. Refund status or a reference does not establish that a provider refund occurred. See the [membership service](../../../backend/internal/service/membership_service.go), payment status register, and [payment verification](02_PAYMENT_PROCESSING/PAYMENT_VERIFICATION.md).
