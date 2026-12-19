# CORS and Security Headers

**Pillar:** 08 — Security and Compliance  
**Status:** IMPLEMENTED in application source; production proxy behavior is not verified.  
**Sources:** `backend/internal/config/config.go`, `backend/cmd/api/main.go`, `backend/cmd/api/routes.go`, `backend/internal/middleware/csrf.go`

## CORS and origin checks

Fiber CORS uses `Config.IsAllowedOrigin`. Production accepts an exact match for `ALLOW_ORIGIN`. Development additionally accepts HTTP localhost or loopback IP origins. CORS allows credentials and the configured API headers/methods in `main.go`.

The CSRF middleware separately checks an Origin, or a Referer-derived origin, when present on mutating requests. CORS approval alone is not authorization.

## CSRF behavior

`CSRFProtect` applies to the `/api` group. Safe methods may receive a readable `huntiq_csrf` cookie containing a random 16-byte hex token. Cookie-authenticated mutations require the matching `X-CSRF-Token` header. Requests with a Bearer authorization header bypass that requirement unless both CSRF values are supplied and mismatch. Public authentication, contact, and selected routes have explicit bypasses; payment/NIDP callbacks and AI paths are exempt by prefix.

The admin auth handler also issues a CSRF cookie alongside the HttpOnly admin session cookie. The full exemption and public-auth lists are in `routes.go` and `csrf.go`; this document summarizes rather than duplicates them.

## Response headers and geographic gate

Backend responses receive `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy: strict-origin-when-cross-origin`, and `Content-Security-Policy: default-src 'none'; frame-ancestors 'none'`. HSTS is added when `DevMode` is false. These are backend response headers; they do not establish the frontend's complete CSP or reverse-proxy configuration.

The API geographic middleware is conditional on `ENABLE_ETHIOPIA_GEOBLOCK`; configured webhook paths are exempt. Actual client-IP/proxy configuration and production behavior require deployment verification.
