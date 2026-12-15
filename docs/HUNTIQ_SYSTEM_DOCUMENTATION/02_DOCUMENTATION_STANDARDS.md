# Documentation Standards
> Rules, naming conventions, and terminology guide for all HUNTIQ documentation.

---

## 1. Parameter ID Format

```
P-{PILLAR}.{L1}[.{L2}[.{L3}[.{L4}]]]
```

- `{PILLAR}` — 3-digit pillar number, zero-padded (001–051)
- `{L1}` — Level 1 sub-parameter (integer, e.g. 1, 2, 10)
- `{L2}` — Level 2 (optional)
- `{L3}` — Level 3 (optional)

Examples:
- `P-021.2.3` = Pillar 21, sub-param 2, sub-sub-param 3
- `P-034.1`   = Pillar 34, Level 1 parameter

**Rules:**
- IDs are permanent. Never reuse a retired ID.
- Deprecated parameters keep their ID and are marked 🔴 DEPRECATED.
- If a parameter moves pillars, its old ID is redirected, not deleted.

---

## 2. Status Codes

| Code | Symbol | Meaning |
|------|--------|---------|
| IMPLEMENTED | ✅ | Fully functional, source-verified |
| PARTIAL | ⚠️ | Some aspects implemented; gaps documented |
| PLANNED | 🔵 | Defined in architecture but not built |
| DEPRECATED | 🔴 | Was implemented, now abandoned or replaced |
| UNVERIFIED | ❓ | Cannot confirm status from available source |

---

## 3. Terminology Standards

| Always Use | Never Use | Notes |
|-----------|-----------|-------|
| `seller tier` | "account level" | The enum is `seller_tier` |
| `buyer tier` | "buyer level" | The enum is `buyer_tier` |
| `membership tier` | "plan" | The column is `membership_tier` |
| `classification system` | "category system" | 7 systems, code names SYS_* |
| `canonical entity` | "master product" | From `canonical_entities` table |
| `listing` | "product" or "post" | Covers sale, rent, announce |
| `announcement` | "post" or "ad" | For listing_type=announce |
| `capability` | "role" or "permission" | Additive per-user functions |
| `portal` | "console" | The 6 admin portal access points |
| `platform owner` | "super admin" or "root" | `platform_owner` role |
| ETB | "ETH" or "Birr" | Ethiopian Birr currency code |
| `Fayda` or `NIDP` | "eKYC provider" | Ethiopian National ID Provider |

---

## 4. Source Reference Format

| Reference Type | Format | Example |
|---------------|--------|---------|
| Go source file | `internal/service/file.go` | `internal/service/fee_service.go` |
| Go function | `package.FunctionName()` | `fees.CalculateListingFee()` |
| DB table | `table_name` table | `products` table |
| DB column | `table.column` | `products.listing_type` |
| DB enum | `enum_name` enum | `seller_tier` enum |
| Migration | `NNN_name.sql` | `001_schema.sql` |
| Config key | `config.go → FIELD_NAME` | `config.go → JWT_SECRET` |
| Platform setting | `platform_settings.key_name` | `platform_settings.broker_fee_rate` |
| Frontend file | `frontend/src/path/file.tsx` | `frontend/src/app/admin/layout.tsx` |
| API endpoint | `METHOD /api/path` | `GET /api/products` |
| Constant | `pkg/constants/file.go → ConstName` | `pkg/constants/fees.go → DefaultBrokerFeeRate` |

---

## 5. File Naming

- Use `SCREAMING_SNAKE_CASE.md` for section files.
- Use `NN_SCREAMING_SNAKE_CASE.md` for top-level files with sequence numbers.
- Subdirectory names use `NN_SCREAMING_SNAKE_CASE/`.

---

## 6. Document Structure

Every section document must include:
1. Title and subtitle with last-verified date
2. All parameters in a consistent table or hierarchy
3. Status codes on every parameter
4. Source references for every claim
5. Known limitations or gaps section at the bottom

---

## 7. What Not to Document

- Do not document planned features that have no code evidence.
- Do not invent parameter names or IDs.
- Do not duplicate content already in another authoritative doc — link to it.
- Do not document third-party library internals.
