# CORS and Security Headers

**Source:** `backend/internal/config/config.go`, `backend/cmd/api/routes.go`, `backend/internal/middleware/`

## CORS Configuration

CORS origin validation is performed by the `IsAllowedOrigin()` method in `config.go`:

```go
func (c *Config) IsAllowedOrigin(origin string) bool {
    if origin != "" && origin == c.AllowOrigin {
        return true
    }
    if c.DevMode {
        if u, err := url.Parse(origin); err == nil {
            if u.Scheme == "http" && h == "localhost" {
                return true
            }
            if ip := net.ParseIP(h); ip != nil && ip.IsLoopback() {
                return true
            }
        }
    }
    return false
}
```

**Production behavior:** Only requests with `Origin` matching `ALLOW_ORIGIN` exactly are permitted.

**Development behavior:** Additionally allows `http://localhost:*` and loopback IP origins.

The CORS middleware uses `IsAllowedOrigin` as its origin validation function.

## CSRF Protection

**Middleware:** `middleware.CSRFProtect()` applied to the `/api` group.

**Mechanism:** Double-submit cookie pattern:
- Cookie name: `huntiq_csrf`
- Header name: `X-CSRF-Token`
- `Secure` flag: set when `!Config.DevMode`

The middleware validates that the cookie value and the header value match for all state-mutating requests (POST, PUT, DELETE, PATCH).

**CSRF-exempt paths:**
```go
ExemptPaths: []string{
    "/api/chapa/webhook",
    "/api/telebirr/webhook",
    "/api/cbe/webhook",
    "/api/webhooks",
    "/api/payments/webhook",
    "/api/identity/callback",
    "/api/ai/chat",
    "/api/ai/translate",
    "/api/ai/health",
}
```

Webhook endpoints must be exempt because external payment providers do not send CSRF tokens. AI endpoints are exempt to allow anonymous browser-based requests.

## Security Headers

Security headers are set at the reverse proxy layer (Nginx or Cloudflare). The Go backend does not set security headers directly. Expected headers in production:

| Header | Recommended Value |
|--------|-----------------|
| `Strict-Transport-Security` | `max-age=31536000; includeSubDomains` |
| `X-Content-Type-Options` | `nosniff` |
| `X-Frame-Options` | `DENY` |
| `Content-Security-Policy` | Restricts script sources to same origin + CDN |
| `Referrer-Policy` | `strict-origin-when-cross-origin` |
| `Permissions-Policy` | Restricts camera, microphone, etc. |

**Note:** These headers are not set in the Go application code. They must be configured at the infrastructure layer.

## Ethiopia Geo-Block

```go
api.Use(middleware.EthiopiaGeoAccess(middleware.GeoPolicyConfig{
    DevMode: d.Config.DevMode,
    EnabledCheck: func() bool {
        return d.Config.EnableEthiopiaGeoBlock
    },
    ExemptPaths: []string{...webhook paths...},
}))
```

When `ENABLE_ETHIOPIA_GEOBLOCK=true`, requests from non-Ethiopian IP addresses are rejected. Payment webhook paths are always exempt (payment providers are not in Ethiopia).
