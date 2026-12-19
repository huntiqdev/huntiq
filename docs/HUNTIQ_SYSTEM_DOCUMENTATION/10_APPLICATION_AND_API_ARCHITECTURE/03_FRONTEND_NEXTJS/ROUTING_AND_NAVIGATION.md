# Routing and Navigation

**Pillar:** 10 — Application and API Architecture  
**Status:** IMPLEMENTED in the App Router; route access and backend permissions must be checked separately.  
**Sources:** `frontend/src/app/`, `frontend/src/components/layout/Header.tsx`, `frontend/src/context/AuthContext.tsx`

## Route Groups

Current public routes include `/`, `/products`, `/products/[id]`, `/buy`, `/sell`, `/rent`, `/find`, `/list`, `/demand`, `/contact`, `/help`, `/privacy`, `/terms`, and `/maintenance`. Authentication is centered on `/auth`, with legacy seller/buyer login and registration pages still present.

Authenticated product workflows are grouped under `/seller/*` and `/buyer/*`. Administration is under `/admin/*`; additional console routes include `/executive-console`, `/moderation-console`, `/operations-console`, `/platform-console`, `/security-console`, `/support-console`, and `/staff`.

The exact set changes with files under `src/app/`. The filesystem route tree and explicit route handlers are authoritative; older names such as `/auth/login` or `/security-console/login` should be checked before use.

## UI Access Checks

Seller, buyer, admin, and console layouts/pages use client-side auth state and role/permission checks in selected routes. These guards shape navigation and page access but are not a security boundary. Backend authentication, authorization, admin passkey session, and geographic scope middleware must independently protect data-changing/API routes.

Do not assume every nested page has its own guard or that a link being hidden makes the underlying endpoint inaccessible. Verify the target page and API route together.
