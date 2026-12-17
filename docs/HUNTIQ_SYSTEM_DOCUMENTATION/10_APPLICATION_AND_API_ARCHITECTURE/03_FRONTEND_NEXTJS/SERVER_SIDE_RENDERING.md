# Server-Side Rendering

**Source:** `frontend/src/app/layout.tsx`, `frontend/package.json`, `frontend/src/app/page.tsx`

## Rendering Strategy

HUNTIQ's frontend is a Next.js App Router application. Pages default to **server-side rendering (SSR)** — server components render on the Node.js server, then hydrate in the browser. Interactive components declare `'use client'` and render in the browser after hydration.

## Component Split

| Component Type | Rendering | Usage |
|----------------|-----------|-------|
| Server components (default) | Node.js server | Static page shells, metadata, SEO tags |
| Client components (`'use client'`) | Browser after hydration | Forms, interactive widgets, AI chat, location selector |

Data-fetching in client components happens in the browser via `fetch('/api/...')` through the Next.js rewrite proxy, not via server-side data loading functions.

## Root Layout

`frontend/src/app/layout.tsx` defines the HTML document structure, applies the language provider (reading the persisted locale), and mounts the shared Header/Footer layout used by all routes.

## Error and Not-Found Boundaries

The app defines both segment-level and global error boundaries:

| File | Purpose |
|------|---------|
| `app/error.tsx` | Root segment error boundary (renders fallback UI for render failures) |
| `app/global-error.tsx` | Fatal boundary covering the `<html>` shell itself |
| `app/not-found.tsx` | 404 page for unmatched routes |

## Metadata and SEO

Next.js metadata API usage in server components provides per-route titles and descriptions. Product detail pages rely on this for search engine indexing. `app/robots.ts` defines crawler rules.

## Maintenance Page

`app/maintenance/page.tsx` renders the user-facing maintenance notice when the Go backend reports maintenance mode. The API returns 503 and the frontend routes users to this page.

## What Is Not Used

| Feature | Status |
|---------|--------|
| Static export (`output: 'export'`) | Not used — SSR runtime required |
| Incremental Static Regeneration (ISR) | Not configured |
| Server Actions (form mutations) | Not used — all mutations go through the Go REST API |
| Route handlers with business logic | Not used — Next.js API routes only proxy to Go |
| Middleware-based edge auth | Not used — auth guards are in layouts/pages |
