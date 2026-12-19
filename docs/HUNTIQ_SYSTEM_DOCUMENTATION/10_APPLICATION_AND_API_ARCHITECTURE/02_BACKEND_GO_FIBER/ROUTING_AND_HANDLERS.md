# Routing and Handlers

**Review date:** 2026-12-19  
**Source:** `backend/cmd/api/routes.go` plus route-registration methods called by the API. The source is authoritative for exact method, path, middleware, and conditional registration. Avoid fixed route counts.

## Route groups

| Group | Prefix | Common middleware |
|---|---|---|
| Public and mixed routes | `/api` | Per-route optional/auth, rate-limit, CSRF, and validation middleware |
| Seller | `/api/seller` | Authenticated seller role |
| Buyer | `/api/buyer` | Authenticated buyer role |
| Admin | `/api/admin` | Authenticated admin, passkey session, admin scope/geographic authorization, then route-specific permission/portal checks |
| Ultra | `/api/ultra` | Authenticated account plus workspace ownership/scope checks |

Admin routes are not all equivalent: permission and portal gates vary per handler. Conditional development OTP/payment routes register only when the corresponding development mode and feature flag are enabled, and still require a test permission and test-account/database safeguards.

## Handler domains

The main route families cover catalog/listings, search, categories/classification, locations, authentication/identity, membership/entitlements, seller/buyer orders, contact privacy, payments, wallet/referrals, administration, organizations/Ultra, upload, AI, and operations. `EntityHandler.RegisterRoutes` registers additional entity endpoints. Handler names and route groups are visible in `routes.go`; the [endpoint register](../04_API_ARCHITECTURE/ENDPOINT_REGISTER.md) provides the human-readable route index.

## High-impact route families added in current migrations

| Method | Path | Access boundary and effect |
|---|---|---|
| GET | `/api/admin/approval-policies` | Admin session, scope, and `admin.approvals.view` or request permission; reads policy records. |
| GET | `/api/admin/approvals` | Admin session, scope, and approval view/request permission; lists permitted approval requests. |
| POST | `/api/admin/approvals` | Requires `admin.approvals.request`; creates an auditable approval request. |
| POST | `/api/admin/approvals/:id/decisions` | Requires `admin.approvals.decide`; records a distinct administrator decision. |
| GET | `/api/admin/payments/verification-cases` | Requires finance investigation or verification permission; lists payment claims/cases. |
| POST | `/api/admin/payments/verification-cases/:caseID/evidence` | Requires `finance.payment.investigate`; stores investigation evidence. |
| POST | `/api/admin/payments/verification-cases/:caseID/decision` | Requires `finance.payment.verify`; records the review decision. |
| GET | `/api/admin/development/payments` | Conditionally registered in development; requires test permission and isolation checks. |
| POST | `/api/admin/development/payments/:orderID/decision` | Conditionally registered in development; records a test-only decision. |

`/api/admin/development/otp` and related test-account/history/invalidate endpoints are also conditionally registered, not public production APIs. `routes.go` is the source of truth for aliases and current middleware ordering.

## Handler responsibilities

Handlers parse transport input, call domain services, and produce HTTP responses. Business rules, ownership, state transitions, and persistence belong in service/repository layers. Exact validation and error responses vary by endpoint; use the relevant handler and DTO rather than assuming one universal example.
