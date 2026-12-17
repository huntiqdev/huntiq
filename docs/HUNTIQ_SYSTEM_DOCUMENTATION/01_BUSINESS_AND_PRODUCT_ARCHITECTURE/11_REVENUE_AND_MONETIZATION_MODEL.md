# DOC-01-11 | Revenue and Monetization Model

**Document ID:** DOC-01-11 | **Pillar:** 01 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10

## Revenue Streams

| Stream | Mechanism | Status |
|--------|-----------|--------|
| Listing fees | % of listing value × time | ✅ Implemented |
| Broker commission | 2% of declared transaction | ✅ Implemented |
| Seller tier upgrades | One-time payment per tier | ✅ Implemented (demo mode) |
| Buyer tier upgrades | One-time payment per tier | ✅ Implemented (demo mode) |
| Reupload fee | Fixed ETB 50 per reupload | ✅ Implemented |
| Referral program | 2% commission to inviter | ✅ Implemented |

## Payment Infrastructure
All revenue collection goes through `payment_orders` table with Telebirr as the live provider.  
Current mode: `payment_operating_mode = demo` — no real money movement until production switch.

## Referral Revenue Sharing
HUNTIQ does not keep referral commissions — they go to the inviter user.  
Platform benefits through user growth from referral program.

## Future Revenue Streams (PROPOSED)
| Stream | Description | Priority |
|--------|-------------|---------|
| Promoted listings | Paid boosting in search results | P2 |
| Featured placement | Homepage/category banner placements | P2 |
| Analytics reports | Paid market intelligence for businesses | P3 |
| API access (Ultra) | Workspace API key revenue | P2 |
| Verification fast-track | Expedited KYC | P3 |
