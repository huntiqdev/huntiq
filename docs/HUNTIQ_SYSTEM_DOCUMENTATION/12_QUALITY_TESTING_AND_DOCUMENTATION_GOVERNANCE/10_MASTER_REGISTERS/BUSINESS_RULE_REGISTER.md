# Business Rule Register

**Source:** service-layer behavior documented across Pillars 01–05; route gates in `backend/cmd/api/routes.go`; policy banks in `backend/ai/policy.json`

## Rule Register

| # | Rule | Enforced Where | Status |
|---|------|----------------|--------|
| BR-01 | Every new listing enters `pending` and requires admin review before public visibility | Product service + product status enum | ✅ |
| BR-02 | Sellers pay a listing fee, admin-verified, before the listing progresses | Listing fee endpoints + fee-payment verify/reject admin routes | ✅ |
| BR-03 | Tier progression is paid and verified: `normal → gold → premium` (seller/buyer), upgrade requests tracked | Upgrade/membership endpoints, payments flow | ✅ |
| BR-04 | Transaction history and order management require seller tier `gold` or above | `RequireSellerTier("gold")` gates | ✅ |
| BR-05 | HUNTIQ operates as central broker; commission accounting follows verified transactions | Broker model services; financial integrity constraints (migration 065) | ✅ |
| BR-06 | Referral commissions accrue to referrer on qualifying actions; self-referral prevented; withdrawals requested and tracked | Referral services/tables; referral limiter | ✅ |
| BR-07 | Listing deletion/payment operations are KYC-gated | Migration 051 gates | ✅ |
| BR-08 | Payment state transitions are validated; demo simulation confined to demo operating mode; absent Telebirr credentials fail closed | Payment handler/services; platform settings mode key | ✅ |
| BR-09 | Admin actions are permission-scoped; user ban is platform-owner exclusive; system repair platform-admin exclusive | Route permission gates | ✅ |
| BR-10 | Settings changes are audit-logged; reason strings captured via the reason-required endpoint | Settings endpoints + `settings_change_log` | ✅ |
| BR-11 | ULTRA enterprises operate through workspaces (domains, staff, API keys, webhooks, CRM, automations) under ULTRA tier, distinct from seller tier enums | ULTRA routes/tables (migrations 052–053) | ✅ |
| BR-12 | Organizations register businesses with member role management | Organization endpoints | ✅ |
| BR-13 | AI answers only within the 28 allowed marketplace domains; excluded domains rejected locally with zero Gemini calls | Policy + Python classifier | ✅ |
| BR-14 | AI never invents price/availability/product; database listings are the authoritative listing source; facts are separated from estimates | AI product/response policy | ✅ |
| BR-15 | AI preserves user language across the four supported locales and localizes fast-path replies and browse labels | Language policy + reply banks + `formatBrowseLabel` | ✅ |
| BR-16 | AI chat transcripts are not retained; history bounded to 4 turns | Conversation policy | ✅ |
| BR-17 | Cross-category discovery links products to canonical entities | Migration 055 canonical entity system | ✅ |
| BR-18 | Platform may enter maintenance mode; webhook/callback paths remain exempt so payment verification continues | `RequireNoMaintenance` exemptions | ✅ |
| BR-19 | Geo-block (Ethiopia-only access) is available but disabled by default | `ENABLE_ETHIOPIA_GEOBLOCK` | ✅ optional |
| BR-20 | KYC via Fayda/NIDP is adapter-ready but provider-unavailable; identity flows degrade without blocking registration | NIDP config posture | ⚠️ provider unavailable |
| BR-21 | Frontend role blocking may diverge from backend entitlement for three executive roles (hr_director, finance_director, vip_account_director) | Known defect entry | ⚠️ defect, documented |
| BR-22 | Five admin console pages rely on layout-level guard only (trust-safety, verification, appeals, refunds, operations) | Known defect entry | ⚠️ defect, documented |
| BR-23 | `/admin/dashboard` renders placeholder data for non-analytics roles | Known defect entry | ⚠️ defect, documented |

Rules marked ⚠️ are recorded defects/limitations, included deliberately so the register reflects reality rather than intent.
