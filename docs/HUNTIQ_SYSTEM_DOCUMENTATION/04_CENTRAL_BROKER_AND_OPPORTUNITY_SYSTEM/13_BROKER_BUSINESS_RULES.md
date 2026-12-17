# Broker Business Rules

**Document ID:** 04/13_BROKER_BUSINESS_RULES  
**Pillar:** 04 — Central Broker and Opportunity System  
**Status:** IMPLEMENTED

## Lead Creation Rules

**BBR-001:** A buyer can only initiate a lead if their phone is verified.  
**BBR-002:** A buyer cannot initiate a lead on their own listing.  
**BBR-003:** A buyer cannot initiate a second pending/accepted lead on the same listing.  
**BBR-004:** Lead creation rate limits by tier: 5/15/30/100 per day for normal/gold/premium/ultra.  
**BBR-005:** A buyer with a fraud investigation flag cannot initiate new leads.

## Lead Response Rules

**BBR-006:** Only the listing's owner can respond to a lead.  
**BBR-007:** A seller must respond within 48 hours or the lead expires automatically.  
**BBR-008:** A suspended seller's pending leads are auto-expired immediately.  
**BBR-009:** If the listing is suspended after a lead is created but before acceptance, the lead is auto-expired.

## Contact Exchange Rules

**BBR-010:** Contact information is only released after the seller accepts the lead.  
**BBR-011:** The seller's phone number is released to the buyer upon acceptance.  
**BBR-012:** The buyer's phone number is NOT automatically released to the seller (buyer controls this).  
**BBR-013:** Contact exchange is logged with timestamp for audit.

## Completion Rules

**BBR-014:** Only the seller can mark a lead as completed.  
**BBR-015:** A lead can only be completed if it is in `accepted` status.  
**BBR-016:** Completion triggers a commission event at the locked commission rate.  
**BBR-017:** A completed lead cannot be disputed for commission reasons after 30 days.

## Commission Rules

**BBR-018:** Commission rate is locked at lead creation time from the seller's current tier.  
**BBR-019:** Tier changes after lead creation do not alter the commission rate for that lead.  
**BBR-020:** Commission is calculated as: `commission_rate * listing_price` for product listings; flat fee for some service categories.  
**BBR-021:** Commission is charged to the seller (deducted from their platform wallet or invoiced).

## Dispute Rules

**BBR-022:** Either party can initiate a dispute within 14 days of lead completion.  
**BBR-023:** A dispute suspends the commission collection until resolved.  
**BBR-024:** Disputes are reviewed by an admin with the governance sub-role.  
**BBR-025:** If a dispute is upheld (transaction did not occur): commission is voided.  
**BBR-026:** If a dispute is denied: commission stands; the disputing party is noted in their account history.

## Anti-Circumvention Rules

**BBR-027:** Sharing contact information before a lead is accepted is a policy violation.  
**BBR-028:** Excessive rejection rates (>80% of leads rejected) trigger an admin review.  
**BBR-029:** Multiple accounts from the same person or device are prohibited.  
**BBR-030:** Commission avoidance (marking deals as "not completed" to avoid fees) is a policy violation subject to suspension.
