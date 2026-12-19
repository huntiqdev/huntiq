# Frontend Project Structure

**Pillar:** 10 — Application and API Architecture  
**Status:** IMPLEMENTED — directory map checked against the current `frontend/` tree.  
**Sources:** `frontend/package.json`, `frontend/next.config.js`, `frontend/src/`, `frontend/vercel.json`

```text
frontend/
├── package.json / package-lock.json
├── next.config.js / tsconfig.json / eslint.config.mjs
└── src/
    ├── app/          App Router pages, layouts, route handlers and boundaries
    ├── components/   Domain UI and shared primitives
    ├── context/      Auth, locale and theme providers
    ├── hooks/        Shared React hooks, including settings
    ├── lib/api/      Domain API modules and common fetch wrapper
    ├── lib/          i18n, config, utilities and application types
    ├── styles/       Global, token, component and admin stylesheets
    └── types/        Shared TypeScript declarations
```

Important implementation files include `src/app/layout.tsx` (root metadata/providers), `src/lib/api/core.ts` (fetch, cookie/CSRF and retry behavior), `src/app/api/auth/session/route.ts` (frontend session-cookie handling), `src/app/api/backend/[...path]/route.ts` (backend proxy path), and `next.config.js` (rewrites and image hosts).

The directory tree is a navigation aid, not an exhaustive route or dependency inventory. Use `rg --files frontend/src` for the current file list; older documentation may refer to removed or renamed components.
