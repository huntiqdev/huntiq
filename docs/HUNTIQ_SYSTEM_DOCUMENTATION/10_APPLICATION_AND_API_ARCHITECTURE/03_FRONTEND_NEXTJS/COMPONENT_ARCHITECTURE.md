# Component Architecture

**Pillar:** 10 — Application and API Architecture  
**Status:** IMPLEMENTED as a domain-organized React component tree; individual component behavior remains route-specific.  
**Sources:** `frontend/src/components/`, `frontend/src/context/`, `frontend/src/hooks/`, `frontend/src/lib/api/`

## Organization

`src/components/` groups reusable UI by domain: admin, AI, authentication, category, errors, forms, layout, location, payment, public discovery/listings, referrals, seller workflows, shared utilities, and base UI primitives. App Router pages live in `src/app/`. Shared auth, locale, and theme contexts live in `src/context/`; API modules are grouped under `src/lib/api/`.

Examples in the current tree include `AIAssistant`, `HomeBannerHero`, `ProductCard`, `LocationSelector`, `ProductForm`, `ImageUploader`, contact privacy components, and admin passkey/payment/approval tools. Older component names in historical plans may no longer match the source tree.

## Composition and Client Boundaries

The root layout is a server component that composes the client shell and shared providers. Interactive components use React state/effects and client directives where required. Styling uses shared CSS plus Tailwind classes; do not assume all styling or data fetching follows one pattern.

Components may call domain API modules or use `fetch` directly. Keep API payloads and authorization behavior anchored to the backend route/handler contract. A component's presence does not prove that its workflow is fully implemented or authorized server-side.
