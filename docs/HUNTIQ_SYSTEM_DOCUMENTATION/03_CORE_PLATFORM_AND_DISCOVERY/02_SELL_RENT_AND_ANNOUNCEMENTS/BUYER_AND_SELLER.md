# Buyer and Seller

**Document ID:** 03/02/BUYER_AND_SELLER  
**Pillar:** 03 — Core Platform and Discovery  
**Status:** IMPLEMENTED

## Role Duality

In HUNTIQ's marketplace, any verified user can act as both a buyer and a seller simultaneously. These are not fixed account types — they are contextual behaviors. A user selling electronics can also be browsing for a used laptop. The same account handles both activities.

## Seller Responsibilities

A seller (a user who has created at least one listing) is responsible for:

- **Accurate listings:** Title, description, images, and price must honestly represent the item
- **Timely lead response:** Sellers should respond to leads within a reasonable time window (the platform shows an average response time, future feature)
- **Honest completion marking:** When a transaction is completed off-platform, the seller should mark it as completed on HUNTIQ. Failure to do so delays commission attribution and distorts analytics
- **Policy compliance:** Listings must not contain prohibited items, services, or deceptive content

## Buyer Responsibilities

A buyer initiating a lead is responsible for:

- **Good faith leads:** Buyers should only initiate leads when genuinely interested, not to scrape contact information
- **Respecting the broker layer:** Buyers should not solicit direct contact before the lead acceptance
- **Lead rate limit:** Buyers must stay within the daily lead rate limit

## Contact Flow Summary

```
Buyer sees listing → Initiates Lead → Seller notified
        ↓
Seller accepts → Platform releases contact details
        ↓
Buyer contacts Seller directly → Negotiation off-platform
        ↓
Transaction completed → Seller marks as done → Commission event
```

## Buyer-Side Features

- **Saved/Favourite Listings:** Buyers can bookmark listings for later review
- **Lead History:** Buyers can view the status of all leads they have initiated
- **Listing Comparison:** (Future feature) compare multiple listings side-by-side

## Seller-Side Features

- **Listing Management Dashboard:** View all listings with status and lead counts
- **Lead Inbox:** View incoming leads, accept/reject, see buyer profiles
- **Performance Analytics:** View counts and lead rates per listing (dashboard)
- **Bulk Actions:** Pause or renew multiple listings at once (future feature)

## Mutual Trust Signals

Both buyers and sellers see each other's trust indicators before a lead is accepted:
- Phone verification badge
- Identity verification badge (future, requires Fayda)
- Membership tier
- Listing history (how many listings, how long on platform)
- Entity affiliation (if the seller is operating as a business)
