# TLS and Certificates

**Pillar:** 08 — Security and Compliance  
**Status:** UNVERIFIED for production edge TLS; the Go API code does not configure an HTTPS listener.  
**Sources:** `backend/cmd/api/main.go`, `backend/internal/config/config.go`, admin session handlers

The API server uses Fiber's HTTP listener. TLS termination is expected to occur outside the Go process if deployed behind a proxy, but the active production proxy and certificate lifecycle were not verified.

Backend responses set HSTS when `DevMode` is false with value `max-age=31536000; includeSubDomains`. Admin session cookies use `Secure` when not in development mode. These settings do not prove that clients connect over HTTPS or that the proxy-to-backend hop is encrypted.

The application does not configure certificate issuance, renewal, minimum TLS version, or certificate rotation. No `preload` directive is set in the HSTS value.
