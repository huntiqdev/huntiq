# External Integrations
> All third-party services and their status. Source-verified. 2026-12-10.

---

## 1. Telebirr — Ethiopian Mobile Money

**Status:** ✅ Implemented | ⚠️ Demo mode (not live)  
**Provider:** Ethio Telecom  
**Service:** `internal/service/telebirr_service.go`

| Config | Env Var | Dev value |
|--------|---------|----------|
| App ID | `TELEBIRR_APP_ID` | HUNTIQ_TELEBIRR_APP |
| App Key | `TELEBIRR_APP_KEY` | — |
| Short Code | `TELEBIRR_SHORT_CODE` | 100200 |
| API Endpoint | `TELEBIRR_API_ENDPOINT` | https://telebirr.et |
| Notify URL | `TELEBIRR_NOTIFY_URL` | /api/payments/webhook/telebirr |
| Return URL | `TELEBIRR_RETURN_URL` | /payment/callback |

**Integration:** Outbound payment initiation → Telebirr checkout URL → user pays → webhook callback → order verification.

**Signature verification:** HMAC-SHA256 (`ComputeHMACSignature()`)  
**Merchant phone:** `platform_settings.telebirr_merchant_phone = 0911223344` (dev)

---

## 2. Fayda / NIDP — Ethiopian National ID

**Status:** ⚠️ Implemented | Not live (`nidp_provider_mode = unavailable`)  
**Provider:** Ethiopian Government NIDP (MOSIP-based eKYC)  
**Service:** `internal/service/nidp_service.go`, `internal/service/fayda_service.go`

| Config | Env Var |
|--------|---------|
| Enable | `NIDP_ENABLED` = false |
| Endpoint | `NIDP_ENDPOINT` |
| Client ID | `NIDP_CLIENT_ID` |
| Client Secret | `NIDP_CLIENT_SECRET` |
| Webhook Secret | `NIDP_WEBHOOK_SECRET` |
| Timeout | `NIDP_TIMEOUT_SEC` = 15 |

**Flow:** FIN → NIDP OIDC/eKYC initiation → awaiting_provider_otp → user enters OTP → webhook → identity_verified = true

**Security:** National IDs masked for display, HMAC-SHA256 hashed for storage. Mock provider disabled for verification approvals.

---

## 3. Google Gemini AI

**Status:** ✅ Implemented | ✅ Live (API key required)  
**Model:** `gemini-1.5-flash` (live DB) / `gemini-3.5-flash` (config default)  
**Integration:** Python subprocess (`backend/ai/script.py`) → HTTP to Gemini API

| Config | Source | Value |
|--------|--------|-------|
| API Key | `GEMINI_API_KEY` env | Required |
| Model | `GEMINI_MODEL` env | gemini-3.5-flash |
| Live model | `platform_settings.ai_model` | gemini-1.5-flash |
| Rate limit | `platform_settings.ai_rate_limit_per_min` | 30/min |
| Timeout | `platform_settings.ai_timeout_seconds` | 15s |

**Python script:** Standard library only (no pip dependencies), binds to loopback, security_policy enforced.

---

## 4. Redis (Optional Caching)

**Status:** ⚠️ Configured but not required  
**File:** `internal/cache/cache.go`

| Config | Env Var | Default |
|--------|---------|---------|
| Address | `REDIS_ADDR` | (empty = no Redis) |
| Password | `REDIS_PASSWORD` | — |
| DB index | `REDIS_DB` | 0 |

If `REDIS_ADDR` is empty, the application runs without caching. The cache layer is an optimization, not a dependency.

---

## 5. SMS Provider

**Status:** ✅ Implemented | ⚠️ Provider config required  
**Service:** `internal/service/sms_service.go`  
**Model:** `internal/models/sms.go` → `SMSProviderConfig`

SMS delivery is abstracted via `SMSManager`. Multiple providers can be configured in the DB (`platform_settings` or provider config table). The active provider is selected at runtime.

**Delivery log:** `SMSDeliveryLog` tracks phone (masked), purpose, provider, status, error_category, retry_count.

---

## 6. WebAuthn (FIDO2)

**Status:** ✅ Implemented and Active  
**Library:** `github.com/go-webauthn/webauthn v0.18.2`  
**Used for:** Admin authentication only

RP ID derived from `FRONTEND_URL` hostname. UV (user verification) set to `VerificationRequired` (enterprise strict).

---

## 7. CBE (Commercial Bank of Ethiopia)

**Status:** 🔵 Planned / stub only  
**Evidence:** Exempt paths reference `/api/cbe/webhook` in CSRF config  
**Webhook endpoint:** Referenced but no CBE service file found

---

## 8. Chapa Payment Gateway

**Status:** 🔵 Planned / stub only  
**Evidence:** Exempt paths reference `/api/chapa/webhook` in CSRF config  
**Webhook endpoint:** Referenced but no Chapa service file found

---

## Integration Status Summary

| Integration | Status | Notes |
|------------|--------|-------|
| Telebirr | ✅ Built / demo mode | Switch `payment_operating_mode = production` |
| Fayda/NIDP | ✅ Built / unavailable | Set `NIDP_ENABLED=true` + credentials |
| Gemini AI | ✅ Live | Requires `GEMINI_API_KEY` |
| Redis | ⚠️ Optional | Set `REDIS_ADDR` to enable |
| SMS | ⚠️ Provider-dependent | Configure active SMS provider |
| WebAuthn | ✅ Live | Used for admin auth |
| CBE | 🔵 Stub | Not implemented |
| Chapa | 🔵 Stub | Not implemented |
