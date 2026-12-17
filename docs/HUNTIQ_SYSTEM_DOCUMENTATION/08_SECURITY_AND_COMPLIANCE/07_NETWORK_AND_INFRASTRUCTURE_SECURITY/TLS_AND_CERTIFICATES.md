# DOC-08-07-03 | TLS and Certificates

**Document ID:** DOC-08-07-03 | **Pillar:** 08 | **Status:** PARTIALLY_IMPLEMENTED | **Reviewed:** 2026-12-10  
**Source:** `backend/cmd/api/main.go`, `backend/internal/service/session_service.go`

---

## Current State

**Development:** HTTP only. Backend listens on `127.0.0.1:8080`. Frontend on `127.0.0.1:3000`.  
**Production:** TLS not configured in application code — expected to be terminated at reverse proxy (Nginx/Cloudflare).

## Cookie Security Interaction
Session cookies are set with `Secure=!DevMode`:
- Dev mode: `Secure=false` — cookies transmitted over HTTP
- Production: `Secure=true` — cookies only transmitted over HTTPS

If production deployment is behind Nginx or Cloudflare, TLS is terminated at the edge. The application itself does not terminate TLS. This is an acceptable architecture **provided** the backend is not directly exposed.

## HSTS
Security headers include HSTS in production mode:
```go
// Configured in main.go global middleware
// Exact HSTS value not fully traced — requires verification
```

## Requirements for Production
- TLS certificate via Let's Encrypt or Cloudflare managed cert — P0
- Backend must only be reachable via reverse proxy — P0
- HSTS header with `includeSubDomains` and `preload` — P1
- Certificate rotation automation — P1
- TLS 1.2 minimum, TLS 1.3 preferred — P0

## Cloudflare GeoIP Integration
Backend reads `CF-IPCountry` header from Cloudflare edge for Ethiopia geoblock (`EthiopiaGeoAccess` middleware). This assumes Cloudflare sits in front of the backend. Direct access bypasses the geoblock check.
