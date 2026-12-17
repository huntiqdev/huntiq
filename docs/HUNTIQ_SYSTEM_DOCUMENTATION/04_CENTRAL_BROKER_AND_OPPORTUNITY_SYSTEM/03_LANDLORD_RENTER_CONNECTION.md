# Landlord-Renter Connection

**Document ID:** 04/03_LANDLORD_RENTER_CONNECTION  
**Pillar:** 04 — Central Broker and Opportunity System  
**Status:** IMPLEMENTED

## Overview

Landlord-renter connections follow the same broker pattern as buyer-seller connections, with rental-specific adjustments for commission timing and lead qualification.

## Lead Creation for Rentals

When a renter initiates a connection on a rental listing:
- Same endpoint as product leads: `POST /api/leads`
- The lead payload includes the listing ID (a rental listing in SYS_PROD with listing_type=rent)
- The renter may include a message describing their household (useful for landlords screening tenants)

## Landlord Qualification Step

For rental listings, landlords may want to qualify tenants before releasing contact information. The broker flow naturally supports this:
1. Lead created → landlord receives notification
2. Landlord reviews the renter's profile (name, tier, verification badge)
3. If the platform supports extended renter profiles (employment status, references), the landlord can review these
4. Landlord accepts or rejects

## Commission Timing for Rentals

**Commission model for rentals:**

Option A (current): Commission is charged at lead acceptance (when contact is exchanged). This is simpler but charges even if the rental deal does not proceed.

Option B (proposed): Commission is charged when the renter moves in (confirmed by landlord). More equitable but harder to enforce because HUNTIQ cannot verify lease signing.

**Current implementation:** Commission is recorded at lead acceptance (Option A) for simplicity.

## Multi-Unit Rentals

A landlord with multiple available units at the same property may receive multiple leads simultaneously. The broker system does not automatically deduplicate leads across similar listings — the landlord manages multiple lead inboxes.

## Renter Lead Rate Limits

Renters initiating many leads per day may be looking for housing (high intent) rather than committing fraud. The lead rate limit for rental leads is higher than for product leads (configurable, default: 10/day for normal tier, 20/day for gold+).

## Rental Connection Completion

After a rental agreement is signed off-platform, the landlord marks the lead as completed. This:
- Records the commission event
- Changes the listing status to "rented" (paused)
- The landlord can reactivate the listing for new tenants when the current tenant leaves
