# Documentation Gap Report
> Things not fully documented and why. 2026-12-10.

---

## Gaps — Feature Present but Not Documented in Detail

| Area | Gap | Reason |
|------|-----|--------|
| CBE payment integration | Only exempt path in CSRF — no service file | Planned, not built |
| Chapa payment integration | Only exempt path in CSRF — no service file | Planned, not built |
| SMS provider configuration | Multiple providers possible, only interface documented | Active provider setup is runtime DB config |
| Ultra workspace branding | `branding_json` and `settings_json` fields — undocumented schema | Free-form JSONB |
| FP&A forecast algorithm | Complex financial model — not fully traced | Service file is 800+ lines |
| Classification engine algorithm | `classification_engine.go` — scoring rules not traced | 500+ line service |
| Product search ranking | Full-text + trigram scoring — not fully documented | DB-level ranking |
| Admin notification delivery | Table exists, delivery mechanism not traced | In-app only? |
| Push notification system | `notifications` table exists, no push endpoint found | Web push not found |
| Maintenance mode implementation | `RequireNoMaintenance` middleware exists, DB toggle not found | May use platform_settings key |

---

## Gaps — Unknown Implementation Status

| Feature | Status | Notes |
|---------|--------|-------|
| Redis caching usage patterns | ❓ | `internal/cache/cache.go` exists, specific usage not traced |
| `demand` page (`/api/auth/demand`) | ❓ | `POST /api/auth/demand` and `/demand` page exist, full flow unknown |
| Merchant branches | ❓ | `merchant_branches` table exists, no handler found |
| Product variants API | ❓ | `product_variants` table exists, no variant API endpoint found |
| Referral token attribution flow | ⚠️ Partial | Model documented, full attribution flow from click to conversion not fully traced |

---

## Gaps — Not Implemented

| Feature | Evidence |
|---------|---------|
| GDPR consent management | Privacy page exists, no consent DB table |
| Right to erasure (data deletion) | No user DELETE endpoint |
| Data retention policy | Not documented in code |
| CBE integration | Stub only |
| Chapa integration | Stub only |
| Real-time messaging/chat | Order request system only, no WebSocket |
| User reviews and ratings | `users.rating` field exists, no review submission |

---

## Files Not Created (Out of Original Plan)

The following documentation files were planned but not created because they would duplicate existing files or have insufficient source evidence:

| Planned | Reason |
|---------|--------|
| `01_BUSINESS_ARCHITECTURE/BUSINESS_MODEL.md` | Covered in `01_EXECUTIVE_SYSTEM_OVERVIEW.md` and `BROKER_FEES.md` |
| `01_BUSINESS_ARCHITECTURE/ACCOUNT_LIFECYCLE.md` | Covered in `AUTHENTICATION.md` and `USER_ROLES.md` |
| `01_BUSINESS_ARCHITECTURE/CENTRAL_BROKER_SYSTEM.md` | Covered in `BROKER_FEES.md` |
| `02_CORE_FUNCTIONALITY/SELL_AND_RENT.md` | Covered in `LISTING_AND_ANNOUNCEMENTS.md` |
| `02_CORE_FUNCTIONALITY/COMMUNICATION.md` | No messaging system found |
| `03_IDENTITY_AND_ACCESS/PRIVACY_AND_CONSENT.md` | GDPR not implemented |
| `04_FINANCIAL_SYSTEM/RECONCILIATION.md` | Covered in `TRANSACTIONS.md` |
| `04_FINANCIAL_SYSTEM/SUBSCRIPTIONS.md` | Covered in `MEMBERSHIP_AND_POLICIES.md` |
| `05_AI_AND_INTELLIGENCE/SEMANTIC_CLASSIFICATION.md` | Covered in `CATEGORY_AND_TAXONOMY.md` |
| `05_AI_AND_INTELLIGENCE/AI_GOVERNANCE.md` | Covered in `HUNTIQ_AI.md` |
| `06_SECURITY_AND_COMPLIANCE/THREAT_MODEL.md` | Covered in `SECURITY_ARCHITECTURE.md` |
| `08_QUALITY_AND_OPERATIONS/PERFORMANCE.md` | Key indexes covered in `DATABASE.md` |
| `08_QUALITY_AND_OPERATIONS/BACKUP_AND_RECOVERY.md` | No backup system found in code |
| `10_CHANGE_MANAGEMENT/*` | Manual process, no automation found |
