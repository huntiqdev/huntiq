# Frontend Project Structure

**Source:** `frontend/src/`

## Directory Tree

```
frontend/
├── package.json
├── next.config.js (or next.config.ts)
├── tailwind.config.ts
├── tsconfig.json
├── postcss.config.js
│
└── src/
    ├── app/                     Next.js App Router
    │   ├── layout.tsx           Root layout (HTML structure, providers)
    │   ├── page.tsx             Home page
    │   ├── globals.css          Global Tailwind CSS
    │   ├── error.tsx            Root error boundary
    │   ├── global-error.tsx     Fatal error boundary
    │   ├── not-found.tsx        404 page
    │   │
    │   ├── admin/               Admin portal pages
    │   ├── auth/                Authentication pages
    │   ├── buyer/               Buyer dashboard
    │   ├── seller/              Seller dashboard
    │   │
    │   ├── products/            Product listing and detail
    │   ├── buy/                 Buy landing
    │   ├── sell/                Sell landing
    │   ├── rent/                Rent landing
    │   ├── find/                Discovery/search
    │   ├── demand/              Demand posting
    │   │
    │   ├── moderation-console/  Content moderation
    │   ├── operations-console/  Operations admin
    │   ├── platform-console/    Platform management admin
    │   ├── security-console/    Security admin + passkey login
    │   ├── executive-console/   Executive reporting
    │   ├── staff/               Staff management
    │   │
    │   ├── contact/             Contact form
    │   ├── help/                Help center
    │   ├── privacy/             Privacy policy
    │   └── maintenance/         Maintenance mode page
    │
    └── components/              Reusable React components
        ├── admin/               Admin-specific components
        ├── ai/                  AI chat widget
        ├── auth/                Login, registration forms
        ├── category/            Category browser, chips
        ├── errors/              Error state components
        ├── forms/               Form components (product, profile)
        ├── layout/              Header, Footer, Sidebar, Nav
        ├── location/            Location selector, GPS
        ├── public/              Public page components (home, banners)
        ├── referral/            Referral program components
        ├── seller/              Seller dashboard components
        ├── shared/              Cross-cutting components
        └── ui/                  Base UI primitives (buttons, inputs, modals)
```

## Key Files

| File | Purpose |
|------|---------|
| `app/layout.tsx` | Root HTML structure, language detection, auth provider |
| `app/page.tsx` | Home page with HomeBannerHero and category browse |
| `components/layout/Header.tsx` | Main navigation with language selector |
| `components/ai/` | AI chat widget with multilingual support |
| `components/location/LocationSelector.tsx` | GPS + search-based location picker |
| `components/category/CategoryBrowser.tsx` | Category drill-down and chip bar |
| `components/public/HomeBannerHero.tsx` | DB-driven hero banner with 2-step discovery |
