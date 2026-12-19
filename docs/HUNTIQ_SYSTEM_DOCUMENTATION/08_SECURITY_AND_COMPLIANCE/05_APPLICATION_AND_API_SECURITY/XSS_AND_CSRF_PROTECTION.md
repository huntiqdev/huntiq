# XSS and CSRF Protection

**Pillar:** 08 — Security and Compliance  
**Status:** PARTIALLY_IMPLEMENTED — API CSRF and response-header controls exist; frontend output requires context-specific review.  
**Sources:** `backend/internal/middleware/csrf.go`, `backend/cmd/api/main.go`, `backend/internal/config/config.go`, `frontend/src/app/layout.tsx`

## CSRF

The API CSRF middleware uses a readable `huntiq_csrf` cookie and matching `X-CSRF-Token` on cookie-authenticated mutating requests. It checks Origin or Referer when supplied. A Bearer authorization header bypasses token enforcement unless both CSRF values are present and disagree. Public auth/contact paths and explicit callback/AI prefixes have exemptions. See [CORS and Security Headers](CORS_AND_SECURITY_HEADERS.md) for the summary and middleware source for the full path list.

Admin session cookies are HttpOnly and SameSite=Lax; the admin handler separately issues the readable CSRF cookie. Do not assume all marketplace credentials use the same storage mechanism.

## XSS and headers

React escapes text by default, but `frontend/src/app/layout.tsx` uses `dangerouslySetInnerHTML` for a theme script. The existence of that use means “no dangerouslySetInnerHTML” is not an accurate claim; the exact script construction and frontend CSP should be reviewed when assessing XSS.

Backend responses set `nosniff`, frame denial, Referrer-Policy, a restrictive API CSP, and production-mode HSTS in `main.go`. These headers do not establish the frontend or reverse proxy policy. No complete XSS audit or browser security test is claimed here.
