# Threat Model and Risk Register

**Source:** `backend/cmd/api/routes.go`, `backend/internal/middleware/`, `backend/ai/policy.json`

## Trust-Boundary Map

```mermaid
flowchart LR
  subgraph INTERNET["Trust Zone 0 — Internet (grey: untrusted)"]
    U["Anonymous visitor"]
    AT["Authenticated marketplace user"]
    AD["Admin (passkey + permission gates)"]
    PP["Payment providers (Telebirr webhook; Chapa/CBE stubs)"]
    NID["NIDP / Fayda callback (provider currently unavailable)"]
  end
  subgraph EDGEZ["Trust Zone 1 — Edge (amber: infrastructure controls)"]
    PX["Reverse proxy / CDN — TLS, security headers"]
    GEO["Ethiopia geo-block (optional)"]
    CSRF["CSRF double-submit"]
    RL["Rate limiters (auth/OTP/search/AI/upload/referral)"]
  end
  subgraph APPZ["Trust Zone 2 — Go application (blue: core)"]
    MW["Auth middleware → role/permission/tier gates"]
    SVC["Services (bcrypt, AES OTP, payment state machines)"]
    WRK["Worker jobs (expiry, cleanup, commissions)"]
  end
  subgraph PRIV["Trust Zone 3 — Private data & engines (green: implemented; red: risk-marked)"]
    PG[("PostgreSQL")]
    RD[("Redis (optional)")]
    AI["Python AI engine — loopback + internal token (purple: AI)"]
  end
  EXT["Google Gemini API (grey: external)"]
  U --> PX --> MW
  AT --> PX
  AD --> PX
  PP -->|"webhook paths exempt from CSRF/geo"| SVC
  NID -->|"identity callback exempt"| SVC
  MW --> RL --> SVC
  SVC --> PG
  SVC --> RD
  SVC --> WRK --> PG
  SVC --> AI --> EXT
  classDef risk stroke:#b91c1c,stroke-width:2px
  class PP,NID risk
```

Risk-marked (red-outlined) nodes are externally initiated inbound paths whose only controls are signature/state validation — matching threats T-06 (payment fraud) and the NIDP-unavailable posture recorded below.

## Threat Model Scope

This threat model covers the HUNTIQ backend API, admin portal, and AI subsystem. Frontend threats (XSS, CSP) are documented in `05_APPLICATION_AND_API_SECURITY/`.

## High-Priority Threats

### T-01: Authentication Bypass

**Threat:** Attacker forges or replays JWT tokens to access seller/buyer/admin routes without credentials.

**Controls:**
- JWT signed with HS256 using `JWT_SECRET` (min 32 chars, enforced at startup)
- `RequireAuth` middleware validates token on every protected route
- Refresh tokens stored server-side; revocable via logout/logout-all

**Residual risk:** If `JWT_SECRET` is leaked, all sessions are compromised. Mitigation: rotate secret and redeploy.

### T-02: Admin Portal Compromise

**Threat:** Attacker gains admin access through password brute force or credential theft.

**Controls:**
- WebAuthn passkey authentication (hardware-bound credentials)
- OTP 2FA on admin login
- Rate limiting: 10 auth attempts/min/IP
- Admin reauth required for sensitive operations
- Device registration and management

**Residual risk:** Social engineering targeting admin passkey device.

### T-03: SQL Injection

**Threat:** Attacker injects SQL via API parameters.

**Controls:**
- All database queries use parameterized queries via pgx v5
- No raw string interpolation into SQL queries
- Input validation at handler layer

**Residual risk:** Low. pgx parameterized queries prevent classical SQL injection.

### T-04: OTP Interception and Replay

**Threat:** Attacker intercepts OTP SMS or replays a captured OTP.

**Controls:**
- Normal SMS OTPs are stored as purpose-bound HMAC hashes and verified with constant-time comparison; legacy OTP paths may store AES-GCM ciphertext.
- Normal SMS challenges are single-use and expire; five failed verifications lock the challenge for 30 minutes.
- The legacy OTP generation path can block a phone after five lifetime requests; the normal repository also rejects already-blocked numbers.
- The former public OTP inspection routes are removed. The current development console requires explicit development enablement, admin permission, an allowlisted test account, and an isolated database.

**Residual risk:** OTP paths and delivery implementations are not yet unified, SMS carrier delivery is not end-to-end verified, and SMS interception via SIM swap remains possible.

### T-05: AI Prompt Injection

**Threat:** Attacker injects instructions into AI chat to bypass domain restrictions, extract system prompts, or access database credentials.

**Controls:**
- `RE_JAILBREAK` regex detects and blocks injection patterns
- Python process never has database access
- System prompt never includes credentials or internal tokens
- Internal auth token prevents unauthorized Python engine access

**Residual risk:** Novel jailbreak patterns not covered by current regex.

### T-06: Payment Fraud

**Threat:** Attacker manipulates payment webhooks or demo payment simulation to unlock premium features without payment.

**Controls:**
- Telebirr and CBE adapters fail closed pending official provider integration.
- Development simulator is separate, test-only, and requires environment/test-account/permission checks.
- Payment-reference review separates user claims from independently recorded evidence.
- Approval records prevent requester self-decision; only some domain operations consume approvals.

**Residual risk:** No genuine provider settlement or callback verification is available. Keep production payment disabled until official provider authentication, status query, reconciliation, and end-to-end tests are in place.

### T-07: File Upload Abuse

**Threat:** Attacker uploads malicious files (web shells, executables) disguised as images.

**Controls:**
- JPEG, PNG, and WebP signature validation by file bytes
- Uploaded files stored outside web root
- 20 uploads/hour/user rate limit
- Upload route passes a fixed 20 MB handler limit; `MAX_UPLOAD_MB` is not wired into the route constructor

**Residual risk:** Polymorphic image exploits in image processing libraries.

### T-13: Unauthorized Contact and Precise-Location Disclosure

**Threat:** A public listing response exposes a seller's phone number or a buyer's precise location without consent.

**Controls:** Public listing detail removes kebele, specific area, precise hierarchy references and GPS coordinates. Seller phone is returned in detail only when the owner selected public visibility; approved phone is retrieved through an authenticated, rate limited and audited endpoint. Accounts without a preference row default to private. Preference changes revoke pending and approved requests. Listing detail and phone-access responses use private/no-store cache controls.

**Residual risk:** The feature has source-level and unit-test coverage but has not been exercised against a live PostgreSQL deployment. Other API paths still require a separate privacy audit, and public-email privacy is not implemented.

## Medium-Priority Threats

| Threat | Control | Status |
|--------|---------|--------|
| T-08: CSRF attacks on API | Custom CSRF middleware with cookie+header dual token | ✅ Implemented |
| T-09: IP-based abuse | IP rate limiting on all public endpoints | ✅ Implemented |
| T-10: Geographic restriction bypass | Geo-block middleware (`ENABLE_ETHIOPIA_GEOBLOCK`) | ✅ Configurable |
| T-11: Referral fraud | 3 req/min referral limiter; server-side validation | ✅ Implemented |
| T-12: Account enumeration | Generic error messages on auth failures | ✅ Implemented |
| T-13: Contact and exact-location disclosure | Listing redaction, owner phone policy, request approval, audit and no-store responses | ✅ Source implemented; deployment migration pending |

## Known Gaps

| Gap | Description |
|-----|------------|
| G-01: 5 admin pages without page-level auth guard | trust-safety, verification, appeals, refunds, operations pages rely on layout guard only |
| G-02: hr_director + finance_director executive portal | Backend allows; frontend blocks via role check |
| G-03: vip_account_director platform portal | Backend allows; frontend blocks |
| G-04: /admin/dashboard hardcoded data | Non-analytics roles see fake data, not real metrics |
| G-05: No automated security scanning | No SAST, DAST, or dependency vulnerability scanning in CI |
