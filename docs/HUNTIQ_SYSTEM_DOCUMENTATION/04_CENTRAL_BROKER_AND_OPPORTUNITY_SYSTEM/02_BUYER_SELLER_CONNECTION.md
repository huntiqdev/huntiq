# Buyer-Seller Connection

**Document ID:** 04/02_BUYER_SELLER_CONNECTION  
**Pillar:** 04 — Central Broker and Opportunity System  
**Status:** IMPLEMENTED

## Connection Initiation

A buyer-seller connection (lead) is initiated when a buyer clicks "Connect" or "Contact Seller" on a listing detail page.

**Endpoint:** `POST /api/leads`  
**Auth required:** Yes (verified buyer)  
**Handler:** `backend/internal/handler/buyer_handler.go`

### Request Payload
```json
{
  "listing_id": "uuid",
  "message": "I am interested in this item. Is it still available?"
}
```

The `message` is optional. Including a personalized message increases lead acceptance rates.

## Seller Notification

After lead creation:
1. The seller is notified via SMS: "You have a new connection request for your listing [title]."
2. The lead appears in the seller's lead inbox on the platform.

## Seller Response

The seller logs into their dashboard and reviews the pending lead. They see:
- The buyer's display name and profile
- The buyer's membership tier and verification badges
- The buyer's optional introductory message
- The specific listing the buyer is interested in

**Endpoint:** `POST /api/leads/:lead_id/respond`  
**Auth required:** Yes (listing owner)  
**Handler:** `backend/internal/handler/seller_handler.go`

### Accept Response
```json
{ "action": "accept" }
```

Upon acceptance:
- Lead status → `accepted`
- The seller's phone number and/or contact email is released to the buyer
- The buyer is notified via SMS
- Commission rate is locked

### Reject Response
```json
{
  "action": "reject",
  "reason": "item_no_longer_available"
}
```

Standard rejection reasons:
- `item_no_longer_available` — item was sold
- `not_a_good_fit` — seller declines for undisclosed reason
- `price_negotiation_failed` — buyer's perceived price is too low

## Lead Expiry

If the seller does not respond within 48 hours (configurable), the lead automatically expires:
- Status → `expired`
- Buyer is notified
- No commission is charged

## Completed Transaction

After contact is exchanged and the transaction happens off-platform, the seller marks the lead as completed:

**Endpoint:** `POST /api/leads/:lead_id/complete`  
**Auth required:** Yes (listing owner)

Upon completion:
- Lead status → `completed`
- Commission event is recorded
- Both parties may be prompted to rate the experience (future feature)
