# Lead Generation

**Document ID:** 04/04_LEAD_GENERATION  
**Pillar:** 04 — Central Broker and Opportunity System  
**Status:** IMPLEMENTED

## What Is a Lead

In HUNTIQ's context, a "lead" is an initiated connection request from a buyer to a seller. The term is borrowed from sales terminology — a lead is a qualified prospect who has expressed genuine interest in a specific listing.

## Lead Quality Signals

Not all leads are equally valuable. The system uses quality signals to filter and prioritize:

**High-quality lead indicators:**
- Buyer has completed phone verification
- Buyer has an ID-verified account (future, requires Fayda)
- Buyer included a personalized message
- Buyer is an upgraded tier (gold/premium/ultra)
- Buyer has a history of completed leads (not excessive rejections)

**Low-quality / suspicious lead indicators:**
- Buyer has many pending, unaccepted leads (may indicate low-quality browsing)
- Buyer's account is recently created (high risk)
- Buyer's account has a fraud flag
- Buyer IP is on a known proxy/VPN list (future enhancement)

## Lead Rate Limits by Tier

| Tier | Max Leads per Day |
|---|---|
| Normal | 5 |
| Gold | 15 |
| Premium | 30 |
| Ultra | 100 |

Rate limits are enforced at lead creation time. If the limit is exceeded, the backend returns `429 Too Many Requests`.

## Duplicate Lead Prevention

A buyer cannot create a second pending lead on the same listing. If a pending lead already exists for the buyer/listing combination:
- The backend returns `409 Conflict`
- The buyer is directed to view the existing lead's status

After a lead is rejected or expired, the buyer can initiate a new lead on the same listing.

## Lead Routing

Leads are automatically routed to the listing's owner. There is no manual routing or assignment in the current implementation. For future multi-agent scenarios (where a business entity has multiple staff members), lead routing to specific team members would be needed.

## Lead Notifications

Lead creation triggers:
1. An SMS notification to the seller: "New connection request for [listing title]"
2. An in-platform notification in the seller's lead inbox

If the seller does not respond within 24 hours, a reminder SMS is sent.

## Lead Data Stored

```
lead_id, buyer_id, seller_id, listing_id, status, 
message, commission_rate, 
created_at, responded_at, completed_at, expired_at
```

Handler: `backend/internal/handler/buyer_handler.go`
