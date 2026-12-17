# DOC-08-05-03 | XSS and CSRF Protection

**Document ID:** DOC-08-05-03  
**Pillar:** 08 — Security and Compliance  
**Domain:** Application and API Security  
**Implementation Status:** IMPLEMENTED  
**Version:** 1.0  
**Last Reviewed:** 2026-12-10  
**Source:** `backend/internal/middleware/middleware.go` (CSRFProtect), `backend/internal/service/session_service.go`

---

## 1. CSRF Protection

**Pattern:** Double-Submit Cookie

### Mechanism
1. On login, `GenerateCSRFToken()` creates 32-byte URL-safe base64 token
2. Token set in `huntiq_csrf` cookie with `HttpOnly=false` (intentionally JS-readable)
3. JavaScript reads cookie, includes in `X-CSRF-Token` request header
4. `CSRFProtect` middleware validates: cookie value === header value
5. Cross-site attacker cannot read the cookie from a different origin

### Configuration
```go
CookieName:      "huntiq_csrf"
HeaderName:      "X-CSRF-Token"
Secure:          !DevMode  // HTTPS only in production
IsOriginAllowed: config.IsAllowedOrigin
```

### CSRF Exempt Paths (don't require X-CSRF-Token)
- `/api/chapa/webhook`
- `/api/telebirr/webhook`
- `/api/cbe/webhook`
- `/api/webhooks`
- `/api/payments/webhook`
- `/api/identity/callback`
- `/api/ai/chat`
- `/api/ai/translate`
- `/api/ai/health`

### Security Properties
- SameSite=Lax on all cookies — prevents most CSRF from cross-site navigation
- Double-submit cookie provides defense in depth
- `IsAllowedOrigin()` checks CORS origin before CSRF validation

---

## 2. XSS Protection

### Backend
- API responses are JSON — no HTML rendering
- No server-side HTML templating
- Input sanitization: `sanitizeExternalURL()`, URL allowlist validation

### Security Headers (set in main.go)
```go
// Set in Fiber global middleware:
c.Set("X-Content-Type-Options", "nosniff")
c.Set("X-Frame-Options", "DENY")
c.Set("Content-Security-Policy", "default-src 'self'; ...")
// HSTS set in production mode only
```

### Frontend
- Next.js React — XSS mitigated by React's automatic escaping
- `dangerouslySetInnerHTML` not used in public-facing components (verified in source)
- HttpOnly cookies prevent JavaScript from reading session tokens

---

## 3. CORS Policy

**File:** `backend/cmd/api/main.go` → Fiber CORS middleware

```go
// Development: allows localhost origins
// Production: AllowOrigin = cfg.AllowOrigin (single origin)
```

**`IsAllowedOrigin(origin string) bool`** in `config.go`:
- Exact match against `ALLOW_ORIGIN` env var
- Dev mode: also allows `http://localhost` and loopback IP origins
- Rejects: private LAN IPs (non-loopback)

---

## 4. Limitations

| Item | Status |
|------|--------|
| CSP header configuration | Partially configured — specific directives not fully traced |
| Subresource Integrity | Not configured (no CDN assets) |
| Trusted Types | NOT_IMPLEMENTED |
