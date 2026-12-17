# DOC-06-04-01 | Integration Register
**Pillar:** 06 | **Status:** ACTIVE | **Reviewed:** 2026-12-10

## All External Integrations

| Integration | Status | Purpose | Config |
|-------------|--------|---------|--------|
| Telebirr | ✅ ACTIVE (demo) | Mobile money payment | TELEBIRR_* env vars |
| Fayda/NIDP | ⚠️ PARTIAL (unavailable) | National ID KYC | NIDP_* env vars |
| Google Gemini | ✅ ACTIVE | AI assistant | GEMINI_API_KEY |
| SMS Provider | ⚠️ PARTIAL | OTP delivery | DB provider_configs table |
| Redis | ⚠️ INSTALLED_UNUSED | Optional caching | REDIS_* env vars |
| CBE | 🚫 NOT_IMPLEMENTED | Bank payment | — |
| Chapa | 🚫 NOT_IMPLEMENTED | Alternative payment | — |
| LinkedIn | 🚫 NOT_IMPLEMENTED | Professional auth | — |
| WebSocket | 🚫 NOT_IMPLEMENTED | Real-time | — |
| Email (SendGrid/SES) | 🚫 NOT_IMPLEMENTED | Admin 2FA email | EmailSender interface |

## Canonical Specifications
- Telebirr: `05_FINANCIAL.../02_PAYMENT_PROCESSING/TELEBIRR_INTEGRATION.md`
- Fayda: `02_USER_IDENTITY.../04_IDENTITY_VERIFICATION/FAYDA_INTEGRATION.md`
- Gemini AI: `07_AI_AND_INTELLIGENCE/02_GEMINI_INTEGRATION/`
