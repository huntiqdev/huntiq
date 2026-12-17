# Security Control Register

**Source:** Pillar 08 documents; route gates in `backend/cmd/api/routes.go`; config validations in `backend/internal/config/config.go`

## Control Register

| # | Control | Type | Implementation Anchor | Status |
|---|---------|------|----------------------|--------|
| SC-01 | JWT authentication with ≥32-char secret | Preventive/technical | `JWT_SECRET` fatal validation; auth middleware | ✅ |
| SC-02 | OTP encryption at rest (AES-256-GCM) and single-use semantics | Preventive | `OTP_ENCRYPT_KEY`; otp schema | ✅ |
| SC-03 | OTP phone blocking after repeated failures | Preventive | Migration 045 | ✅ |
| SC-04 | CSRF double-submit protection with secure cookies | Preventive | CSRF middleware + exemptions | ✅ |
| SC-05 | Strict CORS origin allow-list (dev loopback exception) | Preventive | `IsAllowedOrigin` | ✅ |
| SC-06 | Admin WebAuthn passkeys with challenge/replay protection | Preventive | WebAuthn lib + passkey tables | ✅ |
| SC-07 | Admin re-authentication for sensitive operations | Preventive | Reauth endpoints | ✅ |
| SC-08 | Granular admin permissions; platform-owner/admin exclusives | Preventive | Permission middleware gates | ✅ |
| SC-09 | Rate limiting across auth/OTP/search/AI/upload/referral families | Preventive | Limiter middleware | ✅ |
| SC-10 | Parameterized SQL everywhere (pgx placeholders) | Preventive | Repository layer convention | ✅ |
| SC-11 | AI jailbreak/privacy regex rejection with zero external calls | Preventive | Engine classifier | ✅ |
| SC-12 | AI engine loopback isolation + per-boot internal token | Preventive | Supervisor | ✅ |
| SC-13 | AI DB authority (engine never queries SQL) | Preventive | Tools layer + policy | ✅ |
| SC-14 | Fail-closed startup on missing/invalid secrets | Preventive | config.Load | ✅ |
| SC-15 | Ethiopia geo-block (optional) with webhook exemptions | Preventive | Geo middleware | ✅ optional |
| SC-16 | Maintenance mode circuit breaker | Corrective | Maintenance middleware | ✅ |
| SC-17 | File upload validation (MIME/magic/size/hourly cap) | Preventive | Upload handlers/limiters | ✅ |
| SC-18 | bcrypt password hashing | Preventive | x/crypto usage | ✅ |
| SC-19 | Admin action audit logging incl. settings reasons | Detective | admin_logs/settings_change_log | ✅ |
| SC-20 | Financial audit trail for assumption/scenario changes | Detective | financial_audit_logs | ✅ |
| SC-21 | Abuse report and account appeal intake | Detective/corrective | reports/appeals endpoints | ✅ |
| SC-22 | Session revocation (user logout-all; admin targeted) | Corrective | Session endpoints | ✅ |
| SC-23 | Dev OTP inspection endpoints isolated to development posture | Preventive | Conditional route registration | ✅ |
| SC-24 | Payment webhook signature/state validation; demo simulation confinement | Preventive | Payment handlers | ✅ |
| SC-25 | Automated vulnerability scanning (govulncheck/npm audit/Dependabot) | Detective | — | ❌ gap |
| SC-26 | Security test suites (auth bypass, CSRF negative tests) | Detective | — | ❌ removed with test deletion |
| SC-27 | Security event logging (auth failures, limit rejects) | Detective | — | ❌ gap |
| SC-28 | Page-level guards on five admin console pages | Preventive | Layout guards only | ⚠️ defect |
| SC-29 | Frontend/backend role parity for executive roles | Preventive | Backend gates correct; frontend blocks | ⚠️ defect |
| SC-30 | Real analytics data for non-analytics dashboard roles | Correctness | Placeholder data served | ⚠️ defect |

Controls marked ❌/⚠️ are registered gaps/defects carried deliberately so audits see the true control surface.
