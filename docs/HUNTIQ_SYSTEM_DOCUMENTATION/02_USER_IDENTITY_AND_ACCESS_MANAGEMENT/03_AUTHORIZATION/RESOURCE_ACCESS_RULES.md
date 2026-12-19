# Resource Access Rules

**Document ID:** 02/03/RESOURCE_ACCESS_RULES  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIALLY_IMPLEMENTED; the rules below describe route and handler boundaries in the current source. They do not certify every endpoint or deployment assignment.

## Listings

| Operation | Current access boundary |
|---|---|
| List/search and read an approved listing | Public route with optional authentication; the product query returns only approved, available, unexpired listings from active sellers. |
| Read a non-public listing | Product detail handler permits the owner or an admin to access non-public state; other callers are restricted. |
| Create/update/delete a seller listing | Authenticated seller route group; service/repository operations use the caller's seller ID and ownership-scoped queries. |
| Review a pending listing | Admin route protected by the pending permission. |

## Buyer and Seller Records

Buyer profile and order routes are authenticated and require the buyer role. Seller profile, products, and seller operations use authenticated seller-role routes. Profile update handlers accept allowlisted fields and do not accept role/tier changes.

POST /api/orders is registered with optional authentication middleware, but its handler requires a user ID; route registration alone does not make anonymous order creation available. Seller transaction creation requires authentication and the seller role. Admin transaction listing/status updates require the transactions permission.

## Contact and Identity

Owner phone access uses contact-preference and contact-request endpoints. A requester submits a request, the owner can decide it, and a separate endpoint enforces access to the phone value. Identity verification and status endpoints are scoped to the authenticated account; provider callbacks and administrative review use separate authorization/signature paths.

## Organizations

Organization registration and member endpoints require authentication. Organization review/list routes require named admin permissions. The current route set does not define a public organization-profile read endpoint.

## Administration

The admin route group applies authenticated admin-role, passkey-session, admin-scope, and geographic-authorization middleware. Individual routes additionally require permissions such as pending, products, transactions, or categories. Effective access depends on the stored assignments and scope data, which were not queried in a live environment.

## Limits of This Map

This is not an exhaustive endpoint permission matrix. Do not infer universal public profile access, SQL row-level security, specific finance/operations sub-role names, or uniform audit coverage from this page. For a protected operation, the registered route and its handler/service ownership check are the evidence to inspect.

Source anchors: backend/cmd/api/routes.go; backend/internal/handler/product_handler.go; backend/internal/handler/buyer_handler.go; backend/internal/handler/seller_handler.go; backend/internal/handler/contact_privacy_handler.go; backend/internal/handler/organization_handler.go; backend/internal/middleware/.
