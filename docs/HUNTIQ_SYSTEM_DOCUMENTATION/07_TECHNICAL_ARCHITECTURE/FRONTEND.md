# Frontend Architecture
> Next.js 16.4.6 / TypeScript. Source-verified. 2026-12-10.

---

## Stack

| Component | Technology | Version |
|-----------|-----------|---------|
| Framework | Next.js | 16.4.6 |
| Language | TypeScript | — |
| Styling | Tailwind CSS | 3.4.19 |
| Icons | Lucide React | — |
| Build tool | Turbopack (dev) | — |

---

## Routing (App Router)

All pages use Next.js App Router. Key routes:

| Route | Purpose |
|-------|---------|
| `/` | Home page (HomeBannerHero + tier cards + referral) |
| `/find` | Discovery/search with LocationSelector |
| `/products` | Product listing with location gate |
| `/products/[id]` | Single product detail |
| `/auth` | Unified login/register |
| `/seller/*` | Seller dashboard, product management |
| `/buyer/*` | Buyer dashboard, orders, upgrades |
| `/admin/*` | Admin section (requires admin auth) |
| `/executive-console` | Executive admin console |
| `/security-console` | Security admin console |
| `/platform-console` | Platform admin console |
| `/operations-console` | Operations admin console |
| `/moderation-console` | Moderation admin console |
| `/support-console` | Support admin console |
| `/buy` | Redirect → /products?type=sale |
| `/rent` | Redirect → /products?type=rent |
| `/list` | Redirect → /seller/product/new |
| `/maintenance` | Maintenance mode page |
| `/help`, `/contact`, `/about`, `/privacy`, `/terms` | Static pages |

---

## Context Providers

| Context | File | Purpose |
|---------|------|---------|
| `AuthContext` | `context/AuthContext.tsx` | User auth state, role booleans |
| `LocaleContext` | `context/LocaleContext.tsx` | Active language, translations |
| `ThemeContext` | `context/ThemeContext.tsx` | light/dark/system theme |
| `SettingsProvider` | `hooks/useSettings.tsx` | Platform settings (5 min refresh) |

**Provider hierarchy:**
```
ThemeProvider
  LocaleProvider
    AuthProvider
      SettingsProvider
        ClientShell (Header + Footer)
          {children}
```

---

## Hooks

| Hook | File | Purpose |
|------|------|---------|
| `useLocale()` | `hooks/useLocale.ts` | Language + translations |
| `usePaymentSettings()` | `hooks/usePaymentSettings.ts` | Fee rates, tier prices |
| `useSettings()` | `hooks/useSettings.tsx` | Full platform settings |
| `useApiRequest()` | `hooks/useApiRequest.ts` | API call with loading/error state |
| `useNetworkStatus()` | `hooks/useNetworkStatus.ts` | Online/offline detection |
| `useNotificationSound()` | `hooks/useNotificationSound.ts` | Audio notification |
| `useToast()` | `hooks/useToast.ts` | Toast notifications |

---

## Internationalization (i18n)

**Files:** `frontend/src/lib/language/en.json`, `am.json`, `or.json`, `ti.json`  
**System:** `frontend/src/lib/i18n.ts` — English-fallback merge

### Translation Sections
`nav`, `categories`, `sellerHelp`, `ui`, `errors`, `footer`, `help_page`, `about_page`, `terms_page`, `privacy_page`, `contact_page`, `languages`, `developer`, `seller_nav`, `tier`, `referral`, `demand`, `admin_security`, `finance`, `buyer_nav`, `dashboard`, `buyer_tier_features`, `listing_fee`, `not_found`, `category_browser`, `languages_short`

### i18n Key Namespaces (key examples)
- `ui.hero_slogan_line1` — Banner slogan line 1
- `ui.gps_use_location` — GPS button label
- `languages_short.en` — "EN", `languages_short.am` — "አማ"
- `nav.change_language` — "Change Language" in locale
- `category_browser.search_ph` — Category search placeholder

**Rule:** All UI strings must come from i18n JSON. No hard-coded locale ternaries.

---

## Tailwind Configuration

**File:** `frontend/tailwind.config.js`

Custom breakpoints:
```
xs: 375px  sm: 640px  md: 768px  lg: 1024px  xl: 1280px  2xl: 1536px
```

Custom colors: `brand.*`, `navy.*`, `semantic.*` (success, warning, danger, info, premium)

Font stack: Inter, system-ui, Noto Sans Ethiopic (Amharic/Tigrinya)

Dark mode: `class` strategy (not media query) — theme stored in localStorage.

---

## API Integration

**Base URL (browser):** `/api` → next.config.js rewrite → backend:8080  
**Base URL (server-side):** `http://127.0.0.1:8080/api`

**Files:** `frontend/src/lib/api/` — split into:
- `core.ts` — `fetchAPI`, `fetchAPIWithMeta`, error handling, retry, `getApiBaseUrl()`
- `public.ts` — All public endpoints
- `admin.ts` — All admin endpoints
- `payment.ts` — Payment endpoints
- `membership.ts` — Membership endpoints
- `index.ts` — Re-exports all

### Error Handling
- `ApiError` class with `code`, `status`, `message`
- Retry on 5xx (configurable attempts)
- 503 → redirect to `/maintenance`
- 401 → redirect to login (after debounce to prevent loops)

---

## Key Library Files

| File | Purpose |
|------|---------|
| `lib/taxonomy.ts` | `PUBLIC_CATEGORY_SLUGS`, `resolveCategoryTitle()` |
| `lib/location.ts` | `locName()`, `formatLocationParts()`, `locPath()` |
| `lib/classificationSystems.ts` | 7 system definitions + `getClassificationSystemName()` |
| `lib/discovery-search.mjs` | `buildDiscoverySearchURL()`, `hasDiscoveryLocation()` |
| `lib/errors.ts` | `translateError()` — i18n error messages |
| `lib/webauthn.ts` | WebAuthn client utilities, `base64UrlToBuffer()` |
| `lib/i18n.ts` | Translation loader + `fmtTpl()` template function |

---

## Theme System

Three modes: `light` | `dark` | `system`  
Stored in: `localStorage['huntiq_theme']` or `localStorage['habesha_theme']`  
Applied via: `document.documentElement.classList.add('dark')`  
Anti-flash script injected in `<head>` before first paint.

---

## Admin Layout Architecture

`/admin/*` routes wrapped in `frontend/src/app/admin/layout.tsx`:
- Sidebar with 7 navigation groups
- Folder-style collapsible navigation
- Role-based link visibility
- Enterprise console shortcuts
- Mobile sidebar overlay

**Known issues:** 5 `/admin/*` pages lack page-level auth guards — see `ADMIN_ISSUES.md`.
