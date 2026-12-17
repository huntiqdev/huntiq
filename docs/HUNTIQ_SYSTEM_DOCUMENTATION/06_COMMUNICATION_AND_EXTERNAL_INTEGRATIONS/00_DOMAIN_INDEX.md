# DOC-06-000 | Communication and External Integrations — Domain Index
**Pillar:** 06 | **Status:** ACTIVE | **Reviewed:** 2026-12-10

## Status Summary
| Integration | Status |
|-------------|--------|
| SMS delivery | ✅ IMPLEMENTED (SMSManager, provider-configurable) |
| In-app notifications | ✅ IMPLEMENTED (notifications table) |
| Email notifications | ⚠️ PARTIALLY_IMPLEMENTED (interface defined, no injected provider) |
| Push notifications | ❓ UNVERIFIED (table exists, delivery not traced) |
| Telebirr payment | ✅ IMPLEMENTED (demo mode) |
| Fayda/NIDP | ⚠️ PARTIALLY_IMPLEMENTED (unavailable mode) |
| Google Gemini AI | ✅ IMPLEMENTED |
| LinkedIn OAuth | 🚫 NOT_IMPLEMENTED |
| LinkedIn matching | 🚫 NOT_IMPLEMENTED |
| CBE payment | 🚫 NOT_IMPLEMENTED |
| Chapa payment | 🚫 NOT_IMPLEMENTED |
| WebSocket/real-time | 🚫 NOT_IMPLEMENTED |

## Domain Structure
- `01_MESSAGING/` — Order request messaging (no real-time chat)
- `02_NOTIFICATION_SYSTEM/` — SMS, in-app, email
- `03_REALTIME_COMMUNICATION/` — Not implemented
- `04_EXTERNAL_SERVICE_INTEGRATIONS/` — Telebirr, Fayda, SMS, LinkedIn
- `05_WEB_AND_SOCIAL_LINKS.md`
- `06_INTEGRATION_FAILURE_AND_RECOVERY.md`
