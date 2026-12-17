# Contact and Connection Rules

**Document ID:** 04/07_CONTACT_AND_CONNECTION_RULES  
**Pillar:** 04 — Central Broker and Opportunity System  
**Status:** IMPLEMENTED

## Core Contact Rule

**No direct contact before broker mediation.** Seller contact information (phone number, email) is not visible on listing pages. It is only released after a lead is accepted. This rule is fundamental to the broker model.

## Contact Information Visibility Policy

| Context | What Buyer Sees |
|---|---|
| Listing browse/search results | No contact info |
| Listing detail page (not logged in) | No contact info; "Login to connect" prompt |
| Listing detail page (logged in, no lead) | No contact info; "Connect" button |
| Listing detail page (lead pending) | "Connection request pending" message |
| Lead accepted by seller | Seller's phone number and/or email |

## Connection Request Rules

**Rule 1:** A buyer can only have one active (pending or accepted) lead per listing at a time.  
**Rule 2:** Buyers cannot initiate a lead on their own listing.  
**Rule 3:** A suspended user cannot initiate new leads.  
**Rule 4:** A lead can only be initiated on an active listing (not draft, paused, expired, or suspended).  
**Rule 5:** Lead rate limits apply by tier (5/10/30/100 per day for normal/gold/premium/ultra).

## Seller Response Rules

**Rule 6:** Sellers can accept or reject a lead within 48 hours.  
**Rule 7:** A seller cannot accept their own lead (self-leads are prevented at creation time).  
**Rule 8:** A suspended seller's pending leads are automatically expired.

## Contact Exchange on Acceptance

When a lead is accepted, the platform releases:
- Seller's phone number to the buyer
- Seller's email (if provided and consent is given)
- A link to the listing the lead is about

The buyer's information released to the seller:
- Buyer's display name
- Buyer's membership tier badge
- Buyer's introductory message (if provided)

The buyer's phone number is **not** automatically released to the seller at acceptance — the buyer maintains control over when to share their phone. This protects buyers from unsolicited calls from sellers.

## Post-Contact Rules

After contact exchange:
- Further communication happens off-platform (phone/WhatsApp/in-person)
- Both parties are bound by the platform's terms of service regarding non-circumvention
- The platform does not monitor off-platform communications

## Violation Reporting

Either party can report a connection violation:
- Seller sharing contact before lead acceptance
- Buyer requesting personal information before lead acceptance
- Either party behaving abusively

Reports go to the admin trust and safety queue (`frontend/src/app/admin/trust-safety/page.tsx`).
