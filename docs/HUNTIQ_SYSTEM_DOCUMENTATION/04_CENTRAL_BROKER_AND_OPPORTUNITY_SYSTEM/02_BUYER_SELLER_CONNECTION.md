# Buyer-Seller Enquiry

**Document ID:** DOC-04-02  
**Pillar:** 04 — Central Broker and Opportunity System  
**Review date:** 2026-12-19  
**Status:** `PARTIALLY_IMPLEMENTED`

## Create an enquiry

The current route is `POST /api/orders` (`backend/cmd/api/routes.go`). It uses optional authentication and the `SellerHandler.CreateOrder` handler. The request is validated by `SellerService.CreateOrderRequest`; when a user is authenticated, the account profile supplies the buyer identity. For anonymous requests, name and phone are required. Self-ordering and buyer-tier eligibility checks are applied in the service.

The persisted record is an `order_requests` row. The exact request and response shape is maintained in the [API endpoint register](../10_APPLICATION_AND_API_ARCHITECTURE/04_API_ARCHITECTURE/ENDPOINT_REGISTER.md) and the handler/DTO source; older `/api/leads` examples on this page are obsolete and removed.

## Seller response

An authenticated seller with the required tier can list requests through `GET /api/seller/orders` and update a request through `PUT /api/seller/orders/:id`. The service accepts the status values defined in `SellerService.UpdateOrderStatus`; the repository enforces request ownership. A status such as `completed` is a recorded workflow declaration, not proof of a completed sale or payment.

The listing detail and contact-privacy paths determine what contact information is public or owner-approved. Do not assume that every accepted request automatically reveals a phone number; see [contact and connection rules](07_CONTACT_AND_CONNECTION_RULES.md).

## Boundaries

- The application records interest and response state; it does not provide checkout or escrow for the underlying goods.
- Seller-reported agreement records use a separate endpoint and remain pending/unverified. They do not trigger broker fees or seller payouts.
- SMS delivery, a 48-hour expiry job, review prompts, and automatic listing closure are not established by these order routes.

See the [broker architecture](01_BROKER_ARCHITECTURE.md), [business rules](13_BROKER_BUSINESS_RULES.md), and [API register](../10_APPLICATION_AND_API_ARCHITECTURE/04_API_ARCHITECTURE/ENDPOINT_REGISTER.md).
