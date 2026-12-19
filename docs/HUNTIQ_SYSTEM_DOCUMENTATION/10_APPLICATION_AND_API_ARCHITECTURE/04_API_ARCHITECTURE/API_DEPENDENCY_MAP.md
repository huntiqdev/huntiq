# API Dependency Map

**Pillar:** 10 — Application and API Architecture  
**Status:** PARTIALLY_DOCUMENTED — the map summarizes common code paths; route-specific exceptions and production dependencies must be verified at the endpoint.  
**Sources:** `backend/cmd/api/routes.go`, `backend/cmd/api/main.go`, `backend/internal/handler/`, `backend/internal/service/`, `backend/internal/repository/`

## Common Request Path

API routes are registered under `/api` and inherit global middleware, with additional authentication, permission, rate-limit, and validation middleware selected per route. Many handlers call a service and repositories, but the exact dependency chain is not uniform across every handler. Some handlers or services use repositories directly or perform specialized operations.

| API domain | Main implementation boundary | Persistent/external boundary |
|---|---|---|
| Authentication and sessions | Auth handlers and services; session services | User, OTP, refresh-token, active-session, and admin-session records; SMS/email delivery depends on configured providers. |
| Listings, search, taxonomy, locations | Product/search/category/classification/location handlers and services | PostgreSQL listing, hierarchy, canonical classification, and location data; local media files for uploads. |
| Buyer enquiry and seller workflow | Buyer/seller handlers and services | `order_requests`, notifications, and related product/user state; an enquiry is separate from a verified sale. |
| Payment and membership | Payment, membership, and finance handlers/services | Payment orders/review records and membership entitlements; checked-in production provider adapters can fail closed, so route presence is not settlement evidence. |
| Administration | Admin handlers/services plus passkey, permission, and scope middleware | Admin session/passkey/permission/scope records and domain repositories; gates differ by route. |
| AI | AI handler → Go AI service → local Python subprocess → optional Gemini | Listing and trend queries are performed by Go tools; Python availability depends on runtime packaging and external Gemini configuration. |

## External and Shared Dependencies

PostgreSQL is the principal durable application store. Redis is used by the cache abstraction when reachable; otherwise it falls back to in-memory cache. The Fiber rate limiters are not configured to use that Redis cache and remain process-local. The AI subprocess is optional at API startup: if it cannot start, the Go API logs a warning and continues.

This map is not a call graph or proof of a live deployment. Trace the route registration, handler, service, repository, and adapter for a specific workflow before relying on its dependency claims.
