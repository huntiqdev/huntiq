# Account Upgrade

**Document ID:** 02/05/ACCOUNT_UPGRADE  
**Pillar:** 02 — User Identity and Access Management  
**Status:** IMPLEMENTED (Demo Mode payment)

## Overview

Account upgrade changes a user's membership tier from normal to gold, premium, or ultra. The upgrade is processed through a Telebirr payment. The tier takes effect immediately upon payment confirmation.

## Upgrade Eligibility

A user can upgrade if:
- Their account is in `ACTIVE` status
- Their phone is verified
- They are not under a fraud investigation hold
- They do not already hold the target tier or a higher tier

## Upgrade Flow

1. User navigates to the membership upgrade page (accessible from profile settings or a CTA in listing creation).
2. User selects the desired tier (gold/premium/ultra) and subscription duration (monthly/annual).
3. The frontend displays the price in ETB and a summary of tier benefits.
4. User confirms the selection. Frontend posts to `POST /api/membership/upgrade`.
5. Backend creates a pending payment record and generates a Telebirr payment initiation request.
6. Backend returns a Telebirr payment URL/deeplink to the frontend.
7. Frontend redirects the user to the Telebirr payment flow (or displays the USSD code in demo mode).
8. User completes payment in Telebirr.
9. Telebirr sends a callback to `POST /api/payments/telebirr/callback` on HUNTIQ's backend.
10. The callback handler (`backend/internal/handler/telebirr_handler.go`) verifies the callback signature.
11. Payment is confirmed; the user's `membership_tier` is updated to the new tier.
12. `membership_expires_at` is set to now + subscription duration.
13. Confirmation SMS is sent to the user.

**Current Status:** Telebirr is in DEMO MODE. Payments are simulated; no real money is transferred.

## Tier Downgrade Prevention

Mid-subscription tier downgrades are not allowed. A user on a premium subscription cannot switch to gold until the premium subscription expires. This is enforced at the upgrade endpoint:
- If the user's current tier is higher than the requested tier: return `400 Bad Request` with `cannot_downgrade` error.

## Expiry and Lapse

When a subscription expires:
- `membership_tier` is set back to `normal`
- Listings that exceed the normal quota are automatically paused (not deleted)
- The user is notified via SMS 7 days before expiry and again on expiry day

## Referral-Subsidized Upgrades

If the user has referral credits in their wallet:
- Credits can be applied as a discount on the upgrade payment
- The balance covered by credits reduces the Telebirr payment amount
- Wallet balance is deducted at the time of payment confirmation

## Admin-Granted Upgrades

An admin with the finance sub-role can grant a free tier upgrade (e.g., as compensation for a support incident). This creates a membership record without a Telebirr payment.
