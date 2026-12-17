# Routing and Navigation

**Source:** `frontend/src/app/`

## App Router Architecture

HUNTIQ uses Next.js 16 App Router. Routes are defined by the file system under `src/app/`.

## Public Routes

| URL Pattern | Component | Description |
|-------------|-----------|-------------|
| `/` | `app/page.tsx` | Home page with hero banner and discovery |
| `/products` | `app/products/page.tsx` | Product listing browse |
| `/products/[id]` | `app/products/[id]/page.tsx` | Product detail |
| `/buy` | `app/buy/page.tsx` | Buy intent landing |
| `/sell` | `app/sell/page.tsx` | Sell intent landing |
| `/rent` | `app/rent/page.tsx` | Rent intent landing |
| `/find` | `app/find/page.tsx` | Search and discovery |
| `/contact` | `app/contact/page.tsx` | Contact form |
| `/help` | `app/help/page.tsx` | Help center |
| `/privacy` | `app/privacy/page.tsx` | Privacy policy |
| `/maintenance` | `app/maintenance/page.tsx` | Maintenance mode |

## Auth Routes

| URL Pattern | Description |
|-------------|-------------|
| `/auth/login` | Unified login (seller, buyer) |
| `/auth/register` | Unified registration |
| `/auth/forgot-password` | Password recovery |
| `/auth/reset-password` | Password reset |

## Seller Routes (Authenticated)

| URL Pattern | Description |
|-------------|-------------|
| `/seller/dashboard` | Seller overview |
| `/seller/listings` | Manage listings |
| `/seller/create-listing` | Create new listing |
| `/seller/orders` | Order management |
| `/seller/transactions` | Transaction history |
| `/seller/profile` | Profile settings |
| `/seller/referral` | Referral program |

## Buyer Routes (Authenticated)

| URL Pattern | Description |
|-------------|-------------|
| `/buyer/dashboard` | Buyer overview |
| `/buyer/orders` | Order history |
| `/buyer/profile` | Profile settings |
| `/buyer/referral` | Referral program |

## Admin Routes

| URL Pattern | Description |
|-------------|-------------|
| `/admin/dashboard` | Admin overview (note: has hardcoded data for non-analytics roles) |
| `/admin/products` | Product moderation |
| `/admin/sellers` | Seller management |
| `/admin/analytics` | Platform analytics |
| `/admin/banners` | Hero banner management |
| `/admin/settings` | Platform settings |
| `/admin/notifications` | Notification management |

## Enterprise Console Routes

| URL Pattern | Description |
|-------------|-------------|
| `/security-console/login` | Admin passkey login (NOT `/admin/security-login`) |
| `/moderation-console` | Content moderation portal |
| `/operations-console` | Operations admin portal |
| `/platform-console` | Platform management |
| `/executive-console` | Executive reporting |
| `/staff` | Staff management |

## Navigation Guards

Authentication guards are implemented in layouts and middleware:
- `app/seller/layout.tsx` — redirects non-sellers to login
- `app/buyer/layout.tsx` — redirects non-buyers to login
- `app/admin/layout.tsx` — redirects non-admins to login

**Known issue:** 5 admin sub-pages do not have page-level auth guards: trust-safety, verification, appeals, refunds, and operations pages rely on the layout guard only.
