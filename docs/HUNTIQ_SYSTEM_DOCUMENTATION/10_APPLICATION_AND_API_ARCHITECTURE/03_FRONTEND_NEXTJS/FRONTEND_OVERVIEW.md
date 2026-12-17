# Frontend Overview

**Source:** `frontend/package.json`, `frontend/src/app/`

## Technology Stack

| Component | Technology | Version |
|-----------|-----------|---------|
| Framework | Next.js | 16.4.6 |
| UI library | React | 19.3.1 |
| Language | TypeScript | 5.7.2 |
| Styling | Tailwind CSS | 3.4.19 |
| Icons | lucide-react | ^1.61.0 |
| Build tool | Next.js (webpack) | — |
| Linting | ESLint | 9.39.5 |
| Type checking | tsc | 5.7.2 |

## Router

Next.js **App Router** (introduced in Next.js 13). All pages use the `app/` directory structure with:
- `page.tsx` for route segments
- `layout.tsx` for shared layouts
- `loading.tsx` for loading states
- `error.tsx` for error boundaries
- Route groups `(folder)` for logical grouping without URL segment

## Development Server

```bash
next dev -H 127.0.0.1
```

Binds to localhost only during development (security: prevents network exposure of dev server).

## Production Server

```bash
next start -H 127.0.0.1
```

Also localhost-only. Reverse proxy (Nginx/Caddy) handles external traffic.

## App Route Segments

```
app/
├── page.tsx                    Home page (/)
├── layout.tsx                  Root layout (HTML, fonts, providers)
├── admin/                      Admin portal
├── auth/                       Login, registration
├── buyer/                      Buyer dashboard
├── seller/                     Seller dashboard
├── products/                   Product browsing and detail
├── buy/                        Buy intent landing
├── sell/                       Sell intent landing
├── rent/                       Rent intent landing
├── find/                       Search/discovery
├── demand/                     Demand posting
├── contact/                    Contact form
├── help/                       Help center
├── privacy/                    Privacy policy
├── maintenance/                Maintenance mode page
├── moderation-console/         Admin moderation
├── operations-console/         Admin operations
├── platform-console/           Admin platform management
├── security-console/           Admin security (passkey login)
├── executive-console/          Executive reporting
├── staff/                      Staff management
└── api/                        Next.js API routes (proxied to Go)
```

## Internationalization

4 languages are supported: English (en), Amharic (am), Tigrinya (ti), Afaan Oromo (or).

Translation files are stored in the frontend's i18n directory. The language selector is in the navigation header.
