# Message Lifecycle

**Pillar:** 06 — Communication and External Integrations  
**Status:** PARTIALLY_IMPLEMENTED — enquiries and notifications exist; direct messaging is not established.  
**Sources:** `backend/internal/handler/seller_handler.go`, `backend/internal/repository/seller_repo.go`, `backend/internal/handler/buyer_handler.go`, `backend/cmd/api/routes.go`

## Enquiry message

A buyer's order/enquiry request stores the submitted message in `order_requests.message`. A seller can update the request status and add a seller note through the order workflow. The seller repository records the update and creates an in-app notification for the buyer. This is an enquiry workflow; it does not establish a live chat or completed transaction.

Buyer and seller notification APIs list records and mark them read. Admin notification APIs are separately permission-gated. The source does not establish an automatic real-time push channel.

## Support contact form

`POST /api/contact` requires name, email, and message. It attempts to create an admin notification and stores an `abuse_reports` row with low priority and the message/email in its description. The handler ignores errors from both persistence calls, then returns a success response; that response alone does not prove that the notification or report was saved.

## Routes

The registered buyer, seller, and admin notification routes are in `backend/cmd/api/routes.go`. Admin routes require the `notifications` permission. See the API register for the current route catalog.
