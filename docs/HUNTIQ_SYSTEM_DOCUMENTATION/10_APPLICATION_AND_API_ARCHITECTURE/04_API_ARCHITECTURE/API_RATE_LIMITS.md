# API Rate Limits

**Source:** `backend/cmd/api/routes.go`

## Limiter Inventory

All limiters are Fiber `limiter` middleware instances keyed per IP unless noted. Limits are enforced before handler execution and return HTTP 429 with a JSON body.

| Limiter | Max | Window | Key | Applied To |
|---------|-----|--------|-----|------------|
| `publicLimiter` | 10 | 1 minute | IP | `POST /api/orders`, `POST /api/contact` |
| `searchLimiter` | 60 | 1 minute | IP | `GET /api/products`, `GET /api/products/search` |
| `authLimiter` | 10 (120 in dev) | 1 minute | IP | All auth login/register/reset endpoints (legacy seller/buyer/admin portals included) |
| `otpLimiter` | 10 (50 in dev) | 1 minute | IP | OTP send/verify endpoints; admin login verify; identity OTP endpoints |
| `referralLimiter` | 3 | 1 minute | user ID when authenticated, else IP | `POST /api/{seller,buyer}/referral/accept` |
| `uploadLimiter` | 20 | 1 hour | user ID when authenticated, else IP | `POST /api/upload/image`, `POST /api/upload/image-url` |
| `aiLimiter` | 30 | 1 minute | IP | `POST /api/ai/chat`, `POST /api/ai/translate` |

## 429 Response Bodies

Each limiter returns `{"success": false, "error": "..."}` with a family-specific message:

| Limiter | Error message |
|---------|---------------|
| public / auth | `too many requests — please wait a minute and try again` |
| search | `search rate limit reached — please slow down` |
| otp | `too many OTP requests — please wait a minute` |
| referral | `too many referral code attempts — please wait a minute` |
| upload | `upload limit reached — max 20 images per hour` |
| ai | `Too many AI inquiries. Please wait a moment before asking again.` |

## Development vs Production

Only the auth and OTP limiters relax in development (`APP_ENV=development`): auth raises from 10 to 120 per minute and OTP raises from 10 to 50 per minute. This accommodates local automated flows without loosening production limits. All other limiters keep identical values in both modes.

## Notable Design Points

- Anonymous-accessible endpoints (orders, contact, AI chat) remain rate limited by IP, so unauthenticated abuse is still bounded.
- Upload and referral limiters prefer the authenticated user ID over IP, preventing limit evasion by IP rotation within a session.
- `GET /api/ai/health` is intentionally unlimited so infrastructure probes are never throttled.
- Rate limit decisions are enforced in-process by Fiber's limiter middleware (optionally backed by Redis when `REDIS_ADDR` is configured); there is no external API gateway performing throttling.
