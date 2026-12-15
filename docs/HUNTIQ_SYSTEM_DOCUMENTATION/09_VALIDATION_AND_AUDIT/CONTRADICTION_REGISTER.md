# Contradiction Register
> Conflicts detected between documentation, source code, database schema, and actual behavior.  
> Date: 2026-12-10

---

| ID | Location | Expected | Actual | Severity | Status |
|----|----------|----------|--------|----------|--------|
| C-001 | Frontend `/executive-console/page.tsx` guard | Should match backend `RequirePortal("executive")` which allows `hr_director` and `finance_director` | Frontend guard does NOT include these two roles — they are blocked at console page despite passing backend auth | 🟡 Medium | Open |
| C-002 | Frontend `/platform-console/page.tsx` guard | Should match backend `RequirePortal("platform")` which allows `vip_account_director` | Frontend guard does NOT include `vip_account_director` — blocked at console page | 🟡 Medium | Open |
| C-003 | Frontend `/admin/layout.tsx` sidebar: moderation console link `visible` | Should only show for roles that can access `/moderation-console` | Sidebar shows the link to `isOperationsAdmin` but the console page guard blocks operations roles | 🟡 Medium | Open |
| C-004 | `internal/config/config.go` → `GeminiModel` default | config.go default is `gemini-3.5-flash` | Live `platform_settings.ai_model` = `gemini-1.5-flash` | 🔵 Info | Open |
| C-005 | `pkg/constants/fees.go` default values vs. `platform_settings` live values | `DefaultNormalStartupFee = 1.0%` | Live: `normal_startup_fee = 2` (2%) | 🔵 Info | Open — constants are fallbacks only |
| C-006 | `pkg/constants/fees.go` → `DefaultGoldThreshold = 5900` | Gold seller price should be 5,900 ETB | Live: `seller_gold_price_etb = 500` | 🟡 Medium | Open — config constant disagrees with admin-set value |
| C-007 | `pkg/constants/fees.go` → `DefaultBuyerGoldCost = 5900` | Gold buyer should be 5,900 ETB | Live: `buyer_gold_price_etb = 200` | 🟡 Medium | Open — same issue |
| C-008 | `frontend/src/types/index.ts` → Category type | Has both `name_om` (correct ISO 639-1 for Oromo) and `name_or` (incorrect) fields | Comment in types says `name_or` was incorrectly named, `name_om` is correct | 🔵 Info | Noted — both kept for backward compat |
| C-009 | `internal/models/user.go` → `Capabilities` comment | Lists: 'buyer', 'seller', 'landlord', 'renter', 'service_provider', 'advertiser' | `user_capabilities` table has these; `auth_service.go` JWT may not encode all 6 | ❓ Unverified | Needs trace |
| C-010 | Admin permission middleware: `RequirePermission` function | Initially not found in grep; then found at line 472 of `middleware.go` | Function exists on the `Middleware` struct (receiver method), not a package-level function | 🔵 Info | Resolved — grep missed receiver methods |
| C-011 | `frontend/src/app/admin/dashboard/page.tsx` | Should show role-specific data | Shows generic dashboard with hardcoded static data for all non-analytics roles | 🟡 Medium | Open — see ADMIN_ISSUES.md ISSUE-06 |
| C-012 | 5 `/admin/*` pages | Should require page-level auth | No page-level auth check — URL-bypass possible | 🔴 Critical | Open — see ADMIN_ISSUES.md ISSUE-01 to ISSUE-05 |

---

## Contradictions Resolved

| ID | Resolution |
|----|-----------|
| C-010 | `RequirePermission` exists as middleware.Middleware receiver method at line 472 — not a standalone function. All usages via `d.MW.RequirePermission(...)` are correct. |
