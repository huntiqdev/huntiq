# API Master Register

**Source:** `backend/cmd/api/routes.go`; detailed tables in `10_APPLICATION_AND_API_ARCHITECTURE/04_API_ARCHITECTURE/`

## Register Summary

Total registered routes: **~394** across **29 handler types**, all under the single `/api` prefix on the Go Fiber server (port 8080 default). This register indexes them by family; the full endpoint table with per-route handlers lives in `ENDPOINT_REGISTER.md` in Pillar 10.

## Family Register

| # | Family | Route Count (approx.) | Auth Posture | Key Gate |
|---|--------|----------------------|--------------|----------|
| 1 | Public catalog (products, categories, classification, entity, locations, attributes, banners, public settings, fee options) | ~60 | Public / OptionalAuth | searchLimiter on product browse (60/min/IP) |
| 2 | Orders and public mutations (orders, reports, appeals, contact) | 4 | OptionalAuth + publicLimiter | 10/min/IP |
| 3 | AI (chat, translate, health) | 3 | Optional/none | 30/min/IP; CSRF-exempt chat/translate |
| 4 | Unified auth (login/register/refresh/logout/forgot/reset, capabilities, demand) | ~13 | Mixed | authLimiter 10/min (120 dev) |
| 5 | OTP auth (send/verify/login) | 3 | Public | otpLimiter 10/min (50 dev) |
| 6 | Legacy portal auth (seller/buyer/admin login families) | ~15 | Public | authLimiter |
| 7 | Admin passkeys/sessions (login/register/reauth/list/revoke/logout, dual-path aliases) | ~16 | Mixed; management gated by admin role | RequireRole("admin") |
| 8 | Identity/NIDP (verify, status, callback, OTP verify, phone reconciliation) | 5 | RequireAuth (callback exempt) | otpLimiter on OTP paths |
| 9 | Membership/entitlements (plans, upgrades, display name, badge visibility) | 8 | Mixed | — |
| 10 | ULTRA workspaces (workspaces + domains/staff/keys/webhooks/payment-requests/delivery/CRM/automations/audit) | ~20 | RequireAuth | workspace scoping |
| 11 | Organizations (register, me, members CRUD) | 6 | RequireAuth | — |
| 12 | Seller portal (listings CRUD, attributes, fees, tiers, orders/transactions at gold, profile, notifications, referral set, verification docs, refunds) | ~25 | RequireAuth + role seller | RequireSellerTier("gold") on orders/transactions |
| 13 | Buyer portal (profile, orders, tier upgrades, notifications, referral set, refunds) | ~14 | RequireAuth + role buyer | — |
| 14 | Payments (pricing, requirements, checkout, order status, verify, demo simulate, webhooks, membership OTP) | 10 | Mixed | webhook paths CSRF/geo exempt |
| 15 | Telebirr (webhook, order create/status/list) | 4 | Mixed | — |
| 16 | Wallet/referrals (wallet, ledger, token-link, click tracking) | 4 | RequireAuth | referralLimiter on accepts |
| 17 | Transactions (create) | 1 | RequireAuth + role seller | authLimiter |
| 18 | Uploads (image, image-url) | 2 | RequireAuth | uploadLimiter 20/hour/user |
| 19 | Admin console (account, devices, products/moderation, sellers, locations+hierarchy, analytics, transactions, profit, finance/FPA, fee payments, settings, user actions, system health, notifications, categories+hierarchy) | ~90+ | RequireAuth + role admin | per-route RequirePermission / RequireAnyPermission / platform-owner / platform-admin gates |
| 20 | Dev OTP inspection | 3 | Registered only when `APP_ENV=development` | none beyond registration gate |

## Register Rules

- Route additions/removals must update this family table, the Pillar 10 endpoint register, and the changelog in the same change.
- Auth posture wording must match the middleware actually applied in `routes.go`, never an intended design.
