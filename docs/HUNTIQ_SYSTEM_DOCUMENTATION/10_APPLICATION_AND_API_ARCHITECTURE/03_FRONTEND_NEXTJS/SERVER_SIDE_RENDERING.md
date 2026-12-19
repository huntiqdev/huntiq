# Server-Side Rendering and Client Components

**Pillar:** 10 — Application and API Architecture  
**Status:** IMPLEMENTED with mixed App Router rendering; a route-by-route rendering matrix is not maintained.  
**Sources:** `frontend/src/app/layout.tsx`, page files, client directives, `frontend/src/components/layout/ClientShell.tsx`

## Rendering Model

Next.js App Router components are server components by default unless a file declares `'use client'` or imports a client boundary. The root `layout.tsx` is a server component and composes client providers and the client shell. Interactive pages/components use browser state, event handlers, and client-side API calls where required. Some routes can render server-side content; rendering is not uniform across the app.

## Data and Proxy Calls

The shared API client uses `/api` in the browser and configured backend URLs for server-side calls. Next.js rewrites or deployment proxy configuration route requests to the Go API. Many data-heavy views fetch from client components; inspect each page before claiming server-side data loading, caching, static generation, or SEO behavior.

## Boundaries and Metadata

Root and global error boundaries and root metadata are present. Product detail is an async server page with its own not-found boundary. This does not establish that all routes have per-page metadata or that the deployment uses a particular rendering/cache mode.

No static-export mode or general route-by-route ISR/SSR policy was established in the reviewed configuration. Verify the build output and deployment runtime before making a delivery-mode claim.
