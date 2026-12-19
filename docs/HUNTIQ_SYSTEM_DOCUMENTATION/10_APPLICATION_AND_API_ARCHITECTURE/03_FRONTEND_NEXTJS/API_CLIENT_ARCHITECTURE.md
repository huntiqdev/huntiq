# API Client Architecture

**Pillar:** 10 — Application and API Architecture  
**Status:** IMPLEMENTED with a shared fetch wrapper and domain API modules; some components also call `fetch` directly.  
**Sources:** `frontend/src/lib/api/core.ts`, `frontend/src/lib/api/`, `frontend/next.config.js`, `frontend/src/app/api/`

## URL Routing

Browser calls through the shared client use same-origin `/api`. Next.js rewrites proxy API and upload paths in non-Vercel deployments using `BACKEND_URL` (default `http://localhost:8080`). When `VERCEL` is set, `next.config.js` returns no rewrites; no Vercel routing file is checked in, so production API routing is unverified. Server-side API calls use `BACKEND_URL`, then `INTERNAL_API_URL`, then `http://127.0.0.1:8080` as the base. The `src/app/api/auth/session` route manages frontend authentication cookies, and `src/app/api/backend/[...path]` is a separate proxy route; not every `/api/*` path is implemented by that handler.

## Shared Fetch Behavior

`fetchAPI` and `fetchAPIWithMeta` use native `fetch`, include credentials, and unwrap the shared `{success,data}` response envelope when present. They preserve metadata where requested and raise `ApiError` with message, code, and status. Domain modules under `src/lib/api/` group calls; some components bypass them with direct fetch calls.

The wrapper adds the readable `huntiq_csrf` cookie value to mutating browser requests, retries network failures and selected 408/429/5xx statuses up to two times, attempts one cookie-based refresh after eligible 401 responses, and redirects on selected auth/maintenance responses. Retries can repeat a request, so endpoint idempotency still matters.

## Authentication Boundary

Normal browser sessions use HttpOnly cookies managed through `/api/auth/session`; the user profile is cached separately in local storage. The shared client can also attach a bearer token when a caller supplies one. Refresh uses cookies with credentials and a CSRF header where available. Do not describe the primary browser session token as stored in local storage.

The exact proxy, cookie, trusted-origin, and backend URL behavior depends on deployment configuration. Verify those settings in the target environment.
