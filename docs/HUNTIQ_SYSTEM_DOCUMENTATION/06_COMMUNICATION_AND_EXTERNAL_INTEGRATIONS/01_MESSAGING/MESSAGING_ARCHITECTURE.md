# DOC-06-01-01 | Messaging Architecture
**Pillar:** 06 | **Status:** NOT_IMPLEMENTED (real-time) | **Reviewed:** 2026-12-17

## Current State
HUNTIQ has NO real-time messaging or chat system. No WebSocket implementation was found.

## Available Communication
Contact is facilitated through the **order request system**:
- Buyer clicks contact on a listing → creates `order_request` with message
- Seller sees order requests in dashboard
- Seller phone disclosure on listing detail follows owner-controlled privacy settings: private by default, explicitly public, or released through an approved phone-access request
- Order status updates trigger notifications

## Order Request as Messaging
`order_requests.message` — buyer's initial message
`order_requests.seller_note` — seller's response note

## Future Requirement (PLANNED, P2)
Real-time in-app messaging between buyer and seller:
- WebSocket connection per authenticated user
- Message thread per order_request
- Read receipts
- Typing indicators
- File/image sharing via upload endpoint
- Message retention and history
