# Cloudflare and Reverse Proxy

**Pillar:** 08 — Security and Compliance  
**Status:** PARTIALLY_IMPLEMENTED in source; trusted proxy and edge deployment configuration are unverified.  
**Sources:** `backend/internal/middleware/geoblock.go`, `backend/cmd/api/main.go`, `backend/internal/config/config.go`

The API enables Fiber trusted-proxy checking. Its default trusted list contains loopback and private CIDRs, with additional entries accepted through `TRUSTED_PROXIES`. Client IP interpretation therefore depends on how the proxy network is configured.

When `ENABLE_ETHIOPIA_GEOBLOCK` is enabled outside development mode, the middleware checks `CF-IPCountry`, then `X-Country-Code`, then `X-Geo-Country`. An explicit non-ET value is rejected for ordinary public paths. Root/health, listed callbacks, and `/api/admin` paths are exempt; private or unparseable client IPs also pass. Missing country headers do not reject the request. The gate is a coarse header-based check, not a country-IP database.

The repository does not prove that Cloudflare fronts production, that headers are protected from direct clients, or that the backend port is firewall-restricted. Those deployment controls need operator verification.
