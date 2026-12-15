# HUNTIQ — Executive System Overview
> **Last Verified:** 2026-12-10 | Evidence-based, source-traced

---

## 1. What HUNTIQ Is

HUNTIQ is a **multi-purpose Ethiopian marketplace and platform services ecosystem**. It is not a single-category marketplace. It supports:

| Activity | Listing Type | Classification System |
|----------|-------------|----------------------|
| Buy / Sell physical goods | `sale` | SYS_PROD (14 families) |
| Rent property or items | `rent` | SYS_PRM (property) |
| Offer services | `announce` | SYS_SRV |
| Post jobs / find employment | `announce` | SYS_EMP |
| Gig work / freelancing | `announce` | SYS_GIG |
| Health and medical services | `announce` | SYS_MED |
| Business opportunities / tenders | `announce` | SYS_OPP |

**Core Design Principle:** Location-first, multilingual (EN/AM/OR/TI), tiered access, broker-commission model.

---

## 2. Technology Stack

| Layer | Technology | Version |
|-------|-----------|---------|
| Backend | Go / Fiber v2 | Go 1.26.0 |
| Frontend | Next.js / TypeScript | 16.4.6 |
| Database | PostgreSQL | pgx v5 |
| AI | Google Gemini via Python | gemini-1.5-flash |
| Payment | Telebirr (Ethiopian mobile money) | — |
| Identity | NIDP/Fayda (Ethiopian National ID) | — |
| Cache | Redis (optional) | — |
| Auth | JWT + OTP + WebAuthn (FIDO2) | — |

---

## 3. Scale

| Metric | Value | Source |
|--------|-------|--------|
| Database tables | 61 | `information_schema.tables` |
| Migrations | 65 | `backend/internal/database/migrations/` |
| Canonical categories | 20,528 | `seed.go` → `expectedMasterCategoryCount` |
| Location nodes | 417 | `seed.go` → `expectedMasterLocationCount` |
| Active admin accounts (seeded) | 44 | `users` table |
| Backend handler packages | 33 | `internal/handler/` |
| Backend service packages | 30 | `internal/service/` |
| Background workers | 5 | `internal/worker/` |
| API endpoints (public) | ~90 | `cmd/api/routes.go` |
| API endpoints (admin) | ~90 | `cmd/api/routes.go` |
| Frontend pages | 60+ | `frontend/src/app/` |
| Platform settings keys | 35 | `platform_settings` table |

---

## 4. Business Model

### Revenue Streams
1. **Listing fee** — time-based: startup fee (%) + weekly increment (%) × billable weeks
2. **Broker fee** — 2% deducted from seller on transaction completion
3. **Membership upgrades** — sellers and buyers pay to upgrade tier
4. **Reupload fee** — when a seller re-uploads deleted listings

### Fee Formula (from `pkg/fees/calculator.go`)
```
TotalFeePercent = StartupFee + (BillableWeeks × WeeklyIncrement)
BillableWeeks   = max(0, totalWeeks − FreeWeeks)  // 1 free week default
FeeAmount       = Price × (TotalFeePercent / 100)
SellerPayout    = Price − BrokerFeeAmount
```

### Tier-Based Fee Rates (live values from `platform_settings`)
| Tier | Startup | Weekly Increment | Seller Price |
|------|---------|-----------------|-------------|
| Normal | 2.0% | 0.25% | Free |
| Gold | 1.5% | 0.15% | 500 ETB |
| Premium | 1.2% | 0.10% | 2,000 ETB |
| Ultra | 0.75% | 0.05% | 7,500 ETB |

---

## 5. User Identity Model

```
One HUNTIQ Account (users table)
├── marketplace role: 'seller' (default for all marketplace users)
├── admin role: 'admin' (separate system; 34 sub-roles)
├── seller_tier: normal | gold | premium | ultra
├── buyer_tier: normal | gold | premium | ultra
├── membership_tier: normal | gold | premium | ultra
├── account_entity_type: INDIVIDUAL | COMPANY | GOVERNMENT | OTHER
└── capabilities (additive):
    buyer | seller | landlord | renter | service_provider | advertiser
```

> Note: "seller" in the `role` field means "marketplace user", not necessarily someone listing products. 
> Actual listing capability is controlled by the `seller` or `landlord` **capability**.

---

## 6. Admin Structure

6 dedicated portals with separated concerns:

| Portal | URL | Allowed Roles |
|--------|-----|--------------|
| Executive | `/executive-console` | platform_owner, gov_compliance_officer, legal_counsel, hr_director, ciso |
| Security | `/security-console` | security_admin, ciso, soc_analyst, fraud_investigator, compliance_auditor |
| Platform | `/platform-console` | platform_admin, taxonomy_architect, gis_location_specialist, vip_account_director |
| Operations | `/operations-console` | operations_admin, kyc_verification_officer, product_inspection_officer, dispute_refund_officer, appeals_officer |
| Moderation | `/moderation-console` | content_moderator, moderator |
| Support | `/support-console` | customer_support_lead, support_agent, gold_concierge, premium_concierge, retention_specialist |

> ⚠️ Known issue: `hr_director` and `finance_director` have backend executive portal access but frontend guard does not include them. See `ADMIN_ISSUES.md`.

---

## 7. AI System

```
User message
    ↓
POST /api/ai/chat
    ↓
Go AIService.ProcessQuestion()
    ↓
Python subprocess (backend/ai/script.py)
    ├── Policy validation (ai/policy.json — 15 policy sections)
    ├── Intent classification
    ├── Language detection
    └── Out-of-domain rejection (0 Gemini calls)
        ↓ (if allowed)
Go AIService
    ├── ProductSearchTool (live DB query)
    ├── TrendTool (trending categories)
    └── Python Gemini call (gemini-1.5-flash)
        ↓
ChatResponse (reply + listings + browse URL)
```

**Gemini is not called for:** GREETING, COMPLIMENT, APPRECIATION, ACKNOWLEDGEMENT, GOODBYE, CAPABILITY_QUESTION, USER_PRIVACY_PROTECTION intents.

---

## 8. Payment Flow

```
User requests upgrade/listing fee
    ↓
POST /api/payments/checkout
    ↓
PaymentOrder created (status: CREATED)
    ↓
Telebirr checkout URL returned
    ↓
User pays via Telebirr
    ↓
Webhook: POST /api/payments/webhook/telebirr
    ↓
Order status → SUCCESSFUL
    ↓
Fulfillment: tier upgraded or listing activated
```

**Current mode:** `demo` — payments recorded but Telebirr not live.

---

## 9. Location Architecture

```
ET.json (single 133KB file, 417 nodes)
    ↓ flattenLocationTree() on seed
location_hierarchy table (417 rows)
    ├── country (1)
    ├── region (12 + 2 city-regions: AA, Dire Dawa)
    ├── zone (90, NO bounding boxes)
    ├── city (12)
    ├── subcity (13, 11 with bbox)
    └── woreda (289, 122 with bbox)
```

GPS reverse geocoding uses bounding boxes. Zones cannot be matched by GPS (no bbox).

---

## 10. Known System Gaps

| Gap | Severity | Reference |
|-----|----------|-----------|
| 5 admin pages have no page-level auth guard | Critical | `ADMIN_ISSUES.md` ISSUE-01 to ISSUE-05 |
| `hr_director` and `finance_director` locked out of executive console | Medium | `ADMIN_ISSUES.md` ISSUE-09 |
| `vip_account_director` locked out of platform console | Medium | `ADMIN_ISSUES.md` ISSUE-09 |
| Redis integration present but not required | Info | `config.go` |
| Payment in demo mode | Info | `platform_settings.payment_operating_mode` |
| NIDP/Fayda configured as `unavailable` | Info | `platform_settings.nidp_provider_mode` |
| 90 zones have no GPS bounding boxes | Info | Location query |
