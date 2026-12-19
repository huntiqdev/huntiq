# Error and Loading States

**Pillar:** 10 — Application and API Architecture  
**Status:** PARTIALLY_IMPLEMENTED — route error boundaries, shared error UI, and API-client recovery exist; page-level consistency is unverified.  
**Sources:** `frontend/src/app/error.tsx`, `global-error.tsx`, `not-found.tsx`, `frontend/src/components/errors/`, `frontend/src/lib/api/core.ts`

## Route Boundaries

The root app includes `error.tsx` and `global-error.tsx` boundaries and a root `not-found.tsx`; product detail has its own `not-found.tsx`. These cover specific rendering/routing failures. The reviewed route tree has no general `loading.tsx` convention, so loading feedback is implemented by individual pages/components where needed.

## API Client Behavior

The shared API wrapper parses errors into `ApiError`, retries selected transient/network failures, attempts one cookie refresh for eligible 401 responses, and redirects browser users on auth or maintenance cases. Backend response bodies are not uniform; direct-fetch call sites may handle them differently. Error text may be shown by the calling page, translated through an error code, or replaced with a local fallback.

## Page-Level States

Loading, empty, retry, and error presentations vary by route and component. Inspect the actual page for its state transitions; the presence of a reusable spinner/banner does not mean every request has a consistent state model. No end-to-end test currently establishes error/loading behavior across all user journeys.
