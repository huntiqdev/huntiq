# Bot and Automated Abuse

**Source:** `backend/cmd/api/routes.go`

## Implemented Bot Controls

### IP-Based Rate Limiting

All rate limiters use IP address as the key (except upload and referral limiters which use user ID when authenticated):

```go
KeyGenerator: func(c *fiber.Ctx) string { return c.IP() },
```

This is the primary defense against bots. Rate limiters are applied before authentication, so unauthenticated bots are limited alongside legitimate users.

| Attack Type | Limiter | Limit |
|------------|---------|-------|
| Credential stuffing | Auth limiter | 10/min/IP |
| OTP brute force | OTP limiter | 10/min/IP |
| Scraping | Search limiter | 60/min/IP |
| AI abuse | AI limiter | 30/min/IP |
| Spam submissions | Public limiter | 10/min/IP |

### Response Format Consistency

The API consistently returns JSON for all endpoints, including error responses. This makes scraping detection slightly easier (unusual request patterns) but doesn't actively block bots.

## Not Implemented

| Bot Control | Status |
|-------------|--------|
| CAPTCHA / reCAPTCHA | ❌ Not implemented |
| Browser fingerprinting | ❌ Not implemented |
| JavaScript challenge | ❌ Not implemented |
| Honeypot traps | ❌ Not implemented |
| IP reputation scoring | ❌ Not implemented |
| Cloudflare Bot Management | ❌ Not configured (Cloudflare used for CDN only) |
| User-Agent filtering | ❌ Not implemented |
| Rate limiting by user ID (for authenticated bots) | ⚠️ Partial (upload and referral limiters only) |

## Bot Abuse Scenarios and Current Exposure

| Scenario | Current Defense | Residual Risk |
|---------|----------------|--------------|
| Rotating-IP scraping | None (rate limit bypassed by IP rotation) | High |
| Bulk account creation | Phone uniqueness + OTP cost | Medium |
| Automated search scraping | 60/min search limiter per IP | Medium (bypassable with IP rotation) |
| AI chat automation | 30/min AI limiter per IP | Medium |
| Referral link spamming | 3/min limiter + server validation | Low |

## Recommended Improvements

1. **Cloudflare Bot Management** — Enable Cloudflare Bot Score and challenge suspicious traffic at the CDN layer before it reaches the backend.
2. **CAPTCHA on registration** — Add CAPTCHA challenge to `POST /api/auth/register` to prevent automated bulk registration.
3. **User-Agent blocking** — Block known headless browser user agents at the reverse proxy.
4. **Authenticated rate limiting** — Rate limit by user ID for all authenticated endpoints to catch bots that rotate IPs but reuse accounts.
