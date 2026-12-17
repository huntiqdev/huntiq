# Lead Ownership and Attribution

**Document ID:** 04/05_LEAD_OWNERSHIP_AND_ATTRIBUTION  
**Pillar:** 04 — Central Broker and Opportunity System  
**Status:** IMPLEMENTED

## Lead Ownership

A lead is "owned" by the platform (HUNTIQ) in the sense that it is a broker record. The buyer and seller both have interests in the lead but neither owns it exclusively — the platform controls the contact exchange.

For reporting and commission purposes, a lead is **attributed** to:
- The specific listing (`listing_id`)
- The seller of that listing (`seller_id`)
- The buyer who initiated the connection (`buyer_id`)
- The timestamp of creation
- The commission rate locked at that time

## Attribution Immutability

Once a lead is created, its attribution data (buyer_id, seller_id, listing_id, commission_rate) cannot be changed. This prevents:
- Retrospective commission manipulation (changing the rate after lead creation)
- Attribution disputes (who initiated the connection)
- Commission fraud (substituting a low-commission listing after a lead is accepted)

## Commission Rate Locking

The commission rate applicable to a lead is determined at creation time based on:
- The seller's current membership tier
- The listing's classification system
- Any applicable promotional rates active at that moment

This rate is stored in the `commission_rate` field on the lead record and is used for the commission calculation at completion time, regardless of any tier changes that occur between creation and completion.

## Lead Attribution for Analytics

The admin analytics dashboard can query leads by:
- Creation date range
- Classification system
- Category
- Location
- Seller tier
- Lead status (pending/accepted/completed/etc.)

This attribution data feeds into revenue forecasting in the FP&A engine (`backend/internal/fpa/revenue.go`).

## Multiple Leads on Same Listing

A single listing can have multiple accepted leads over its lifetime (e.g., if a service provider is hired by multiple clients). Each lead is a separate attribution event. All completed leads generate separate commission events.

For product listings, once an item is sold, the seller should mark it as sold (pausing the listing) to prevent further leads.

## Lead Attribution in Disputes

If a buyer or seller disputes the commission (claiming the transaction did not occur), the dispute resolution process uses the lead record as evidence:
- When was the lead created?
- Was it accepted (contact exchanged)?
- Was it marked as completed?
- When did the transaction notionally occur?

The lead record combined with the transaction record provides the audit trail for dispute resolution.
