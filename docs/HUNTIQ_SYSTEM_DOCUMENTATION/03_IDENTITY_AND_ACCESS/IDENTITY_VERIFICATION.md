# Identity Verification (Fayda / NIDP)
> Ethiopian National ID integration. Source-verified. 2026-12-10.

---

## Overview

HUNTIQ integrates with Ethiopia's **National Identity Program (NIDP)**, also known as **Fayda**, the government's MOSIP-based eKYC system.

**Current status:** `nidp_provider_mode = unavailable` (platform_settings). Integration is built, the provider is not live.

---

## Identity Verification Statuses
**Source:** `internal/models/identity.go`

| Status | Meaning |
|--------|---------|
| `pending` | Verification request submitted |
| `verified` | National ID confirmed |
| `rejected` | Verification failed |
| `escalated` | Referred to manual review |
| `expired` | Session or token expired |

---

## Credential Types
| Code | Description |
|------|-------------|
| `national_id` | Ethiopian National ID (FIN) |
| `passport` | Ethiopian Passport |
| `kebele_id` | Kebele identification card |

---

## Fayda Service Architecture

**Files:** `internal/service/fayda_service.go`, `internal/service/nidp_service.go`

```
User submits FIN (Fayda Identification Number)
   ↓
MaskNationalID()          — mask for display (never show raw FIN)
HashNationalID()          — HMAC-SHA256 for DB storage indexing
   ↓
OfficialNIDPAdapter.InitiateVerification()
   ↓ (if NIDP enabled)
HTTP POST to NIDP OIDC/eKYC endpoint
   ↓
Response: { session_uid, status: "awaiting_provider_otp" | "pending" | "unavailable" }
   ↓
NationalIDOTPService.SendProviderBoundOTP()   — send OTP to provider-verified phone
   ↓
User enters OTP
   ↓
NationalIDOTPService.VerifyProviderBoundOTP()
   ↓
NIDP webhook callback: POST /api/identity/callback
   ↓
users.identity_verified = true
users.identity_verification_status = "verified"
users.legal_name set from NIDP response
users.legal_name_verified_at set
```

---

## NIDP Config
| Config Field | Env Var | Required for live |
|-------------|---------|-----------------|
| `NIDPEnabled` | `NIDP_ENABLED` | `true` |
| `NIDPEndpoint` | `NIDP_ENDPOINT` | MOSIP/OIDC base URL |
| `NIDPClientID` | `NIDP_CLIENT_ID` | OAuth client |
| `NIDPClientSecret` | `NIDP_CLIENT_SECRET` | OAuth secret |
| `NIDPWebhookSecret` | `NIDP_WEBHOOK_SECRET` | Signature verification |
| `NIDPTimeoutSec` | `NIDP_TIMEOUT_SEC` | Default: 15s |

---

## KYC Requirements per Tier

**Source:** `internal/models/identity.go` → `UpgradeKYCRequirements`

| Tier Upgrade | Requires National ID OTP | Requires Identity Verification |
|-------------|------------------------|-------------------------------|
| normal → gold | ✅ | Optional (configurable) |
| gold → premium | ✅ | ✅ |
| normal → ultra | ✅ | ✅ |

**Platform setting:** `fida_otp_required_for_upgrade = true`

---

## Verification Session Tables
| Table | Purpose |
|-------|---------|
| `identity_verifications` | Per-user verification record |
| `verification_sessions` | Fayda/NIDP session lifecycle tracking |

---

## Admin KYC Management
**Endpoints:** `GET /admin/identity/pending`, `PUT /admin/identity/:id/resolve`  
**Permission:** `sellers` or `trust_safety`  
**Admin UI:** `/admin/verification`

---

## Phone Reconciliation
**Endpoint:** `POST /api/identity/reconciliation/verify`  
When NIDP provider returns a different phone than the user's registered phone, reconciliation flow aligns both numbers with HMAC-keyed verification.

---

## Mock Provider (Disabled)
`MockFaydaDevProvider` exists in code but always returns `unavailable` status. It is explicitly disabled from approving verifications to comply with NIDP rules.
