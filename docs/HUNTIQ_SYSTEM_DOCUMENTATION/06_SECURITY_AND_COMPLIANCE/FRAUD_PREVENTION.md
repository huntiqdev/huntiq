# Fraud Prevention and Abuse Controls
> Source-verified controls. 2026-12-10

---

## 1. Phone Bogus Detection
**File:** `pkg/validations/phone.go` → `IsBogusEthiopianPhone()`

Rejects: all-same-digit suffixes, fewer than 3 unique digits, any digit 6+ times, 4+ consecutive identical, ascending/descending runs ≥6, block repetition patterns. Test admin phones exempted.

## 2. OTP Rate Limiting
**File:** `pkg/validations/otp_limiter.go`

Progressive lockout on OTP send/verify failures. Failed attempts counted per phone per time window. Excessive failures → `blocked_phones` table.

## 3. Referral Abuse Controls
**File:** `internal/service/referral_service.go`

- Normal buyers (tier=normal) generate **zero commission** for inviter — prevents fake account farms
- Commission recorded as `pending` during holding period — reversal possible before withdrawal
- Anti-pattern: User creates fake upgrades → earns commission → gets refund → keeps commission. **Blocked by:** pending status + holding days before withdrawal eligibility
- `referral_suspended` flag: temporary block on referral rewards
- `referral_permanently_blocked` flag + reason: lifetime block

## 4. Trust & Safety System
**Table:** `moderation_cases`  
**Endpoint:** `GET /admin/trust/reports` (requires trust_safety permission)

Abuse report lifecycle: pending → investigating → resolved / dismissed. Priority levels: low, normal, high, critical.

## 5. Payment Fraud Controls

### Currency Tolerance Check
**File:** `internal/service/payment_service.go` → `validateProviderPayment()`  
Tolerance: 0.1% (not 10%) — `SettingCurrencyTolerancePercent = 0.1`

### Demo Mode Protection
- Demo orders cannot be manually verified via polling
- Webhook processing disabled in demo mode
- Order type `demo_mock` blocked from real fulfillment

### Idempotency
- `payment_provider_reference_claims` table prevents duplicate webhook processing
- Order fulfillment checks `FulfillmentStatus == "completed"` before re-executing

### HMAC Webhook Verification
- Telebirr webhooks verified via HMAC-SHA256 (`ComputeHMACSignature`)
- Signature checked before any order status update

## 6. Referral Token Security
**File:** `internal/service/referral_token_service.go`  
**Table:** `referral_tokens`

- High-entropy token (crypto/rand)
- IP hash and user-agent hash stored for attribution (no raw PII)
- Attribution expires (referral_events.expires_at)
- Status progression: clicked → registered → converted → expired

## 7. Content Prohibition
**File:** `internal/service/product_service.go` → `checkProhibitedContent()`

Titles and descriptions scanned for prohibited content before listing creation. Exact prohibited terms not documented here (enforcement detail).

## 8. Enquiry Limits
**Platform settings keys:**
- `enquiry_account_limit_per_hour` = 30
- `enquiry_duplicate_cooldown_minutes` = 0

## 9. Admin Auth Throttling
**File:** `internal/service/admin_auth_service.go`  
`CheckThrottling()` counts recent failed attempts per identifier+IP in 5-minute window. Excessive failures block further attempts.

## 10. National ID Security
**File:** `internal/service/fayda_service.go`

- `MaskNationalID()` — masked before display
- `HashNationalID()` — HMAC-SHA256 for storage indexing without reversibility
- Mock Fayda provider disabled for verification approvals
- Production: OfficialFaydaOIDCProvider required
