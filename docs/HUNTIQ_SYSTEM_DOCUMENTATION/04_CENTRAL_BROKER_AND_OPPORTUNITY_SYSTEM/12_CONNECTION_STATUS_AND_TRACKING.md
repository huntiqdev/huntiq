# Connection Status and Tracking

**Document ID:** 04/12_CONNECTION_STATUS_AND_TRACKING  
**Pillar:** 04 — Central Broker and Opportunity System  
**Status:** IMPLEMENTED

## Status Values

| Status | Description | Terminal? |
|---|---|---|
| `pending` | Lead created; awaiting seller response | No |
| `accepted` | Seller accepted; contact exchanged | No |
| `rejected` | Seller declined the lead | Yes |
| `expired` | Seller did not respond within timeout | Yes |
| `completed` | Transaction confirmed by seller | Yes |
| `disputed` | Under admin review due to complaint | No |
| `resolved` | Dispute resolved (sub-status: upheld or denied) | Yes |
| `cancelled` | Buyer withdrew the lead before seller responded | Yes |

## Status Transitions

```
pending → accepted → completed
        → rejected (terminal)
        → expired (terminal, automated)
        → cancelled (terminal, buyer action)

accepted → completed (terminal)
         → disputed → resolved
```

## Transition Rules

| Transition | Actor | Conditions |
|---|---|---|
| pending → accepted | Seller | Listing must be active |
| pending → rejected | Seller | Any time |
| pending → expired | System | 48 hours without response |
| pending → cancelled | Buyer | Before seller responds |
| accepted → completed | Seller | After off-platform transaction |
| accepted → disputed | Either party | With dispute reason |
| disputed → resolved | Admin (governance sub-role) | After investigation |

## Status Tracking for Each Party

**Buyer view:**
- "Pending" — waiting for seller
- "Accepted — contact received" — seller accepted; seller's contact shown
- "Rejected" — seller declined
- "Expired" — seller did not respond
- "Completed" — transaction done

**Seller view:**
- "New request" — pending, action required
- "Accepted by you" — connection made
- "Rejected by you" — declined
- "Completed" — marked done

## Admin Tracking

Admin analytics (`frontend/src/app/admin/operations/page.tsx`) provide:
- System-wide lead count by status
- Average response time by seller tier
- Rejection rate by category
- Completion rate by seller
- Dispute rate by category and location

These metrics help identify patterns of abuse and areas where the broker flow needs improvement.

## Lead History

The full history of a lead (every status change with timestamp and actor) is stored in a `lead_events` table or as a JSON log field. This history is accessible by admins and both parties in the lead.
