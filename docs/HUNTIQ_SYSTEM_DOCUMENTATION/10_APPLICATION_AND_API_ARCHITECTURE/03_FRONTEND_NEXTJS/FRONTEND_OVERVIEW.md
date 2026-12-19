# Frontend Overview

**Pillar:** 10 — Application and API Architecture  
**Status:** IMPLEMENTED in source; deployment and browser verification are separate.  
**Sources:** `frontend/package.json`, `frontend/package-lock.json`, `frontend/next.config.js`, `frontend/src/app/`

## Technology

The frontend is a Next.js App Router application using React, TypeScript, Tailwind CSS, PostCSS, ESLint, and lucide-react. Declared and resolved package versions are in `package.json` and `package-lock.json`; these do not prove deployed runtime versions.

## Application Areas

The `src/app/` tree contains public discovery and listing pages; auth, seller, buyer, and admin flows; staff and executive/moderation/operations/platform/security/support consoles; and help, contact, privacy, terms, and maintenance pages. Shared layouts, components, contexts, hooks, API modules, localization data, and utility functions live under `src/`.

The root layout defines site metadata and composes theme, locale, authentication, settings, and client-shell providers. Page rendering mixes server and client components. API and upload paths use same-origin routing with environment-specific proxy behavior.

## Commands

`npm run dev`, `build`, `start`, `lint`, `typecheck`, and `test` are declared in `package.json`. CI runs lint, typecheck, and build. The declared test script currently has no matching frontend test files in the repository tree.
