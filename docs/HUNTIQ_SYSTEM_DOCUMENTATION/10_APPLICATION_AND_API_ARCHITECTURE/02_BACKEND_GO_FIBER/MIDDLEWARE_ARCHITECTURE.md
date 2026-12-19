# Middleware Architecture

**Pillar:** 10 — Application and API Architecture  
**Status:** IMPLEMENTED in source; route requirements and deployment proxy behavior are route-specific/unverified.  
**Sources:** `backend/cmd/api/routes.go`, `backend/internal/middleware/`, `backend/internal/config/config.go`

## API group order

The `/api` group registers `OptionalAuth`, maintenance gating, Ethiopia geolocation access, and CSRF protection before route handlers. Route-level limiters and authorization middleware are then applied according to each registered endpoint. A generic role matrix would hide these per-route combinations.

`OptionalAuth` enriches context when a valid bearer token is present; protected routes still apply their own authentication checks. Admin routes commonly also require a passkey-authenticated admin session, active geographic assignment, and a specific permission.

## Geographic check

The Ethiopia gate is disabled by default and bypassed in development mode. When enabled, it checks edge country headers (`CF-IPCountry`, `X-Country-Code`, `X-Geo-Country`); an explicit non-ET value is rejected for ordinary public routes. Admin/root/health/callback paths and private or unparseable client IPs have bypass behavior. It is not an IP-to-country database and missing country headers are not rejected.

## CSRF

For cookie-authenticated mutations, middleware checks a readable `huntiq_csrf` cookie against `X-CSRF-Token` using constant-time comparison. It checks Origin/Referer when supplied. Bearer-authenticated requests bypass token enforcement unless both CSRF values are supplied and mismatch. Public auth/contact and explicit callback/AI paths have bypass rules. Cookies use SameSite=Lax; security mode sets Secure outside development.

CORS and response-header behavior are detailed in the security documentation. No production proxy or trusted-proxy configuration is established here.
