# Network Security

**Source:** `backend/internal/config/config.go`, `backend/cmd/api/routes.go`, `backend/Dockerfile`

## Network Architecture

HUNTIQ runs behind a reverse proxy. The Go backend listens on `APP_PORT` (default: 8080) for plain HTTP. TLS termination occurs at the reverse proxy layer (Nginx, Caddy, or Cloudflare).

```
Internet → Cloudflare/CDN → Reverse Proxy (TLS) → Go Backend (plain HTTP 8080)
                                                 → Python AI Engine (loopback only)
                                                 → PostgreSQL (private network)
                                                 → Redis (private network, optional)
```

## TLS Configuration

TLS is not configured in the Go application. It is handled at the infrastructure layer. Required TLS settings for production:

- TLS 1.2 minimum; TLS 1.3 preferred
- Strong cipher suites (ECDHE, AES-256-GCM)
- HSTS header with `max-age=31536000; includeSubDomains`
- Certificate auto-renewal via Let's Encrypt or Cloudflare

## Loopback Isolation

The Python AI subprocess binds exclusively to `127.0.0.1` (loopback). It is not accessible from any network interface, including internal LAN. Only the Go process on the same machine can reach it.

## Payment Webhook Security

Some payment-named paths are exempted from geo-block and CSRF filters so a future external callback can reach the application. The current Telebirr/CBE paths do not establish a working provider callback; exemptions must be paired with provider authentication before any state change.

A middleware exemption is not provider authentication. Current Telebirr and CBE services fail closed; provider-specific callback verification is not implemented or production-verified. Do not treat an exempt path or a registered route as a secure payment callback.

## Ethiopia Geo-Block

The `EthiopiaGeoAccess` middleware can restrict access to Ethiopian IP addresses when `ENABLE_ETHIOPIA_GEOBLOCK=true`. This is a business-level control (HUNTIQ is an Ethiopia-focused marketplace) rather than a security control. It does not replace authentication.

Exempt paths that bypass geo-block:
```
/api/telebirr/webhook
/api/payments/webhook/:provider
/api/identity/callback
```

## Internal Service Communication

| Service Pair | Protocol | Authentication |
|-------------|---------|---------------|
| Go ↔ PostgreSQL | TCP (pgx) | Username/password via DSN |
| Go ↔ Redis | TCP | Optional password |
| Go ↔ Python AI | HTTP loopback | X-Internal-Token header |
| Go ↔ Gemini API | HTTPS | GEMINI_API_KEY header |
| Go ↔ Telebirr | HTTPS | App ID + App Key |
| Go ↔ NIDP/Fayda | HTTPS | Client ID + Client Secret |
