# Subscription and Membership Billing

**Document ID:** 05/03_SUBSCRIPTION_AND_MEMBERSHIP_BILLING  
**Pillar:** 05 — Financial and Payment System  
**Status:** DEMO_MODE

## Billing Model

HUNTIQ uses a **manual renewal model** (not automatic recurring billing). Users must actively choose to renew their membership at the end of each billing period. There is no auto-charge.

This model is simpler than automatic recurring billing (no stored payment credentials, no automatic charges) and appropriate for a market where users may change payment methods or mobile numbers between billing periods.

## Subscription Plans

| Plan | Tier | Price (ETB) | Duration |
|---|---|---|---|
| Gold Monthly | gold | Configurable | 30 days |
| Gold Annual | gold | Configurable (discount) | 365 days |
| Premium Monthly | premium | Configurable | 30 days |
| Premium Annual | premium | Configurable (discount) | 365 days |
| Ultra Monthly | ultra | Configurable | 30 days |
| Ultra Annual | ultra | Configurable (discount) | 365 days |

Prices are configured in admin settings and not hardcoded.

## Subscription Record

When a user upgrades, a subscription record is created:
- `user_id`
- `tier` — gold/premium/ultra
- `started_at` — timestamp when payment confirmed
- `expires_at` — started_at + duration
- `transaction_id` — link to the payment transaction
- `is_active` — boolean

## Subscription Check

The user's active tier is determined by checking for an active subscription record where `expires_at > now`. The tier is included in the JWT `tier` claim for fast access without a DB lookup on each request.

**Note:** The JWT tier claim represents the tier at login time. If a subscription expires between JWT issuance and use, the JWT may show a higher tier than the user currently holds. The 15-minute TTL limits this window.

For sensitive tier-dependent operations (quota checks at listing creation), the backend fetches the current tier from the subscription record (not from JWT claims).

## Renewal Reminder

A background job runs daily to find subscriptions expiring within 7 days and sends reminder SMS messages. A second reminder is sent on the expiry day.

Background job: see `10_APPLICATION_AND_API_ARCHITECTURE/02_BACKEND_GO_FIBER/BACKGROUND_PROCESSES.md`

## Billing Disputes

If a user is charged but the tier was not applied (e.g., due to a callback failure), the user can contact support. An admin with the finance sub-role can:
- Review the transaction and subscription records
- Manually apply the tier upgrade if the payment is confirmed in Telebirr
- Issue a refund if the payment cannot be matched to a subscription
