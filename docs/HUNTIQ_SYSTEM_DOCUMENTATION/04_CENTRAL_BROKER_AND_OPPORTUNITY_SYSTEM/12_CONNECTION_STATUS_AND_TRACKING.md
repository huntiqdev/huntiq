# Order Request Status and Tracking

**Document ID:** DOC-04-12  
**Pillar:** 04 — Central Broker and Opportunity System  
**Review date:** 2026-12-19  
**Status:** `PARTIALLY_IMPLEMENTED`

## Persisted status

Order requests are stored in `order_requests.status` (`varchar(20)`, default `pending`; migration 022). The current seller service accepts `contacted`, `accepted`, `declined`, `completed`, `closed`, or `cancelled` for seller updates. The buyer order route has a cancellation operation. A status change is workflow state and does not independently establish a completed transaction.

| Value | Current meaning |
|---|---|
| `pending` | New enquiry awaiting response |
| `contacted` | Seller records that contact was made |
| `accepted` | Seller accepts the enquiry |
| `declined` | Seller declines the enquiry |
| `completed` | A party-declared order-request outcome; not verified sale settlement |
| `closed` | Request closed by seller workflow |
| `cancelled` | Request cancelled |

These are values observed in the current service and schema; they do not define a timeout-based state machine. The repository review did not verify a 48-hour expiry, `expired`, `disputed`, or `resolved` order-request state, a `lead_events` history table, or the proposed analytics described in older drafts.

## Separate agreement report status

Seller-reported agreements are stored separately in `transactions` with `tx_scope='reported_agreement'`, `status='pending'`, and `agreement_verification_status='unverified'`. Admin close/cancel updates that record but does not verify a sale or payment. See [opportunity lifecycle](08_OPPORTUNITY_LIFECYCLE.md) and [broker rules](13_BROKER_BUSINESS_RULES.md).
