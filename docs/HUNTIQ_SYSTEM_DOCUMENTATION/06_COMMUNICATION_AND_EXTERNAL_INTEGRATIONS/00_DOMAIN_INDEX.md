# Communication and External Integrations — Domain Index
**Pillar:** 06 — Communication and External Integrations  
**Source:** provider services/adapters and route registration.  

**Review date:** 2026-12-19

## Status summary

| Capability | Current status | Evidence limit |
|---|---|---|
| SMS OTP dispatch | `PARTIALLY_IMPLEMENTED` | AfroMessage adapter exists; credentials, connectivity, and delivery are not verified. |
| In-app notification records | `PARTIALLY_IMPLEMENTED` | Persistence exists; reliable end-to-end delivery/reads are not established. |
| Email notifications | `NOT_IMPLEMENTED` | Interface only; no provider implementation/injection verified. |
| Push delivery | `NOT_IMPLEMENTED` / `UNVERIFIED` by channel | No complete push provider delivery flow verified. |
| Telebirr payment | `BLOCKED` | Adapter fails closed; no live merchant flow. |
| Fayda/NIDP | `PARTIALLY_IMPLEMENTED` | Provider boundary exists; official access and production verification unverified. |
| Google Gemini | `PARTIALLY_IMPLEMENTED` | Source integration exists; runtime provider behavior unverified. |
| LinkedIn OAuth/profile matching | `NOT_IMPLEMENTED` | No OAuth/import integration found. |
| CBE and Chapa payment | `BLOCKED` / `NOT_IMPLEMENTED` | CBE adapter is pending; Chapa adapter is absent. |
| WebSocket/chat | `NOT_IMPLEMENTED` | No realtime chat path verified. |

## Domain structure

- `01_MESSAGING/` — enquiry and message-related requirements; no complete real-time chat service is established.
- `02_NOTIFICATION_SYSTEM/` — persisted notifications and channel requirements.
- `03_REALTIME_COMMUNICATION/` — planned/design documentation; WebSocket delivery is absent.
- `04_EXTERNAL_SERVICE_INTEGRATIONS/` — provider-specific status and integration boundaries.
- `05_WEB_AND_SOCIAL_LINKS.md` — external profile/link handling.
- `06_INTEGRATION_FAILURE_AND_RECOVERY.md` — failure principles and evidence boundary.

Use the [Pillar 12 integration register](../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/EXTERNAL_INTEGRATION_REGISTER.md) for the cross-domain status source.
