# Component Architecture

**Source:** `frontend/src/components/`

## Component Organization

Components are organized into 13 directories by domain:

### admin/ — Admin Portal Components
Admin dashboard widgets, moderation tables, user management panels, analytics charts, settings forms, banner management. Used by `/admin/*` and console pages.

### ai/ — AI Chat Widget
The AI chat interface. Displays conversation history, listing cards returned by the AI, browse URL buttons, and suggested queries. Handles multilingual input (4 languages). The chat widget is a floating panel available on product pages.

Key component: `AIChatWidget.tsx` — connects to `POST /api/ai/chat` and renders `ChatResponse` including `ListingCard[]`.

### auth/ — Authentication Components
Login forms, registration forms, OTP input, forgot password flow, passkey prompts. Used by `/auth/*` pages.

### category/ — Category Components
Category browser with hierarchical drill-down, chip bar for quick category filtering, category icon display, breadcrumb navigation.

Key components:
- `CategoryBrowser.tsx` — hierarchical tree navigation
- `CategoryChipBar.tsx` — horizontal scrolling category chips

**Previous bug (fixed):** Category icons were displaying as text. Fixed by removing the `getCategoryEmoji()` guessing function and using DB-stored icons directly.

### errors/ — Error State Components
Empty state illustrations, error messages, loading skeletons. Used throughout.

### forms/ — Form Components
Product creation/editing form (`ProductForm.tsx`), profile edit forms, search forms. The product form includes the smart category wizard (name-first posting with AI-driven category suggestion).

### layout/ — Layout Components
`Header.tsx` — main navigation with language selector, auth status, role-based menu items.
`Footer.tsx` — site footer.
`LanguageSelector.tsx` — 4-language switcher with localized labels.

**Previous bug (fixed):** Language selector showed 'LN' instead of language code. Fixed by correcting `SHORT_LOCALE_LABELS`.

### location/ — Location Components
`LocationSelector.tsx` — 2-step flow: GPS detection → manual search fallback. Uses `searchLocationHierarchy` API endpoint.

**Previous bug (fixed):** GPS was never working because frontend read `data.resolved_levels` instead of `data.matched_location`. Fixed.

### public/ — Public Page Components
`HomeBannerHero.tsx` — DB-driven hero banner with center slogan, docked discovery bar, 2-step location→intent flow. Admin images loaded from `hero_banners` table.

### referral/ — Referral Components
Referral link display, stats dashboard, withdrawal request form, commission history.

### seller/ — Seller Dashboard Components
Stats cards, listing management table, order management, upgrade tier prompt.

### shared/ — Cross-Cutting Components
Pagination, modals, confirmation dialogs, notification bell, toast notifications.

### ui/ — Base UI Primitives
Button, Input, Select, Modal, Card, Badge, Spinner, Table — the design system building blocks. Styled with Tailwind CSS.

## Component Conventions

| Convention | Description |
|-----------|------------|
| `'use client'` directive | Client components declare this; server components omit it |
| TypeScript props interfaces | All component props typed with explicit interfaces |
| Tailwind classes | All styling via utility classes, no CSS modules |
| lucide-react icons | Consistent icon library |
| `fetch()` API calls | Direct fetch to `/api/*` backend endpoints |
