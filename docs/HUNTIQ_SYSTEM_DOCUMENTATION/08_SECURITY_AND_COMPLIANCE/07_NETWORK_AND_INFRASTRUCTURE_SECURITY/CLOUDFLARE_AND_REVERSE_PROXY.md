# DOC-08-07-04 | Cloudflare and Reverse Proxy

**Document ID:** DOC-08-07-04 | **Pillar:** 08 | **Status:** PARTIALLY_IMPLEMENTED | **Reviewed:** 2026-12-10  
**Source:** `backend/internal/middleware/geoblock.go`, `backend/cmd/api/main.go`

---

## GeoIP Header Support

The Ethiopia geoblock middleware reads country information from edge headers:

```go
country := c.Get("CF-IPCountry")       // Cloudflare
if country == "" { country = c.Get("X-Country-Code") }
if country == "" { country = c.Get("X-Geo-Country") }
```

If country header is explicitly non-ET and non-empty → 403 with support contact message.  
Private/loopback IPs always pass regardless of headers.

## Trusted Proxy Configuration
Fiber is configured with `EnableTrustedProxyCheck: true` and `EnableIPValidation: true`.  
Trusted proxy CIDR list loaded from env var at startup. Without a correctly configured proxy CIDR, `c.IP()` may return proxy IP instead of real client IP.

## Exempt Paths (Always Allowed)
`/`, `/health`, `/api/health`, `/api/admin/*`, webhook paths

## Current Gap
If the backend is accessed directly (bypassing Cloudflare/proxy), geoblock can be bypassed because:
- No TLS is terminated at the backend
- The geoblock is header-based, not IP-range-based

**Recommendation (P0):** Ensure backend port is firewalled to accept connections only from reverse proxy IP.
