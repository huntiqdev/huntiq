# API Rate Limits

**Pillar:** 10 — Application and API Architecture  
**Status:** IMPLEMENTED in route registration; limits are process-local and production behavior depends on client-IP/proxy configuration.  
**Sources:** `backend/cmd/api/routes.go`, Fiber limiter configuration

## Route Limiter Inventory

| Limiter | Limit/window | Key | Registered routes |
|---|---:|---|---|
| Public | 10/minute | IP | `POST /api/orders`, `POST /api/contact` |
| Search | 60/minute | IP | `GET /api/products`, `GET /api/products/search` |
| Authentication | 10/minute; 120/minute in development | IP | Unified and legacy registration/login/recovery, refresh, selected password changes, and transaction creation. |
| OTP | 10/minute; 50/minute in development | IP | OTP send/verify, admin login verification, and protected identity OTP/reconciliation verification. |
| Referral | 3/minute | Authenticated user ID when present, otherwise IP | Seller/buyer referral acceptance. |
| Contact privacy | 10/minute | Authenticated user ID when present, otherwise IP | Contact phone request, decision, and protected phone read. |
| Upload | 20/hour | Authenticated user ID when present, otherwise IP | `POST /api/upload/image` and `/api/upload/image-url`. |
| AI | 30/minute | IP | `POST /api/ai/chat`, `POST /api/ai/translate`. |

Limiter responses use HTTP 429 and family-specific JSON messages. `GET /api/ai/health` has no route limiter. Verify the route registration for exceptions; similar paths can have different middleware.

## Storage and Deployment Limits

The Fiber limiter instances are constructed without a shared storage backend, so counters are in-process. Configuring Redis for the application cache does not make these counters distributed. Multiple API instances can therefore enforce independent limits. Keys use Fiber's client IP; the effective IP depends on trusted-proxy and deployment configuration, which was not verified here.

Only auth and OTP limits are relaxed by the development-mode branch shown above. These source values do not prove limits configured at an external gateway or proxy.
