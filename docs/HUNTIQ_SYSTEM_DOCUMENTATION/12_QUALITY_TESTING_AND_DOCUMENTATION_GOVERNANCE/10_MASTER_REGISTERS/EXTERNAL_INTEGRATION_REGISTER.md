# External Integration Register
**Pillar:** 12 — Quality, Testing and Documentation Governance  

**Review date:** 2026-12-19  
**Sources:** `backend/internal/config/config.go`, provider services/adapters, `backend/cmd/api/routes.go`, and `backend/ai/script.py`.

| Integration | Source evidence | Current status | Verified behavior and limits |
|---|---|---|---|
| Google Gemini | Python AI engine and Go supervisor; `GEMINI_API_KEY`, `GEMINI_MODEL` | `PARTIALLY_IMPLEMENTED` | Outbound integration code exists. Runtime key, availability, response quality, and production operation were not verified. |
| Telebirr | `TelebirrAdapter`, legacy service/handler, provider configuration | `BLOCKED` | Current adapters fail closed. No official merchant integration, signature/query verification, or real settlement verified. |
| CBE | `CBEAdapter` | `BLOCKED` | Adapter reports integration pending; no working CBE payment route/merchant integration verified. A middleware exemption is not an endpoint. |
| Chapa | Middleware exemption name only; no supported adapter verified | `NOT_IMPLEMENTED` | No live client or verified callback integration. Exemption path does not prove a route is registered. |
| AfroMessage SMS | `AfroMessageProvider` in `sms_service.go`; config fields and migration 075 | `PARTIALLY_IMPLEMENTED` | Adapter issues outbound requests when selected/configured. Provider credentials, account, connectivity, delivery, and production use were not verified. |
| Ethio Telecom SMS | `EthioTelecomProvider` | `BLOCKED` | Provider boundary returns an integration-pending error. |
| Fayda/NIDP | Identity services, handlers, callback path and config | `PARTIALLY_IMPLEMENTED` | Provider-facing code exists; official access, callback authenticity, and end-to-end production verification are unverified. |
| LinkedIn OAuth/profile import | No provider route/client flow found | `NOT_IMPLEMENTED` | Social/profile data fields do not establish OAuth or import support. |
| Email delivery | `EmailSender` interface exists | `NOT_IMPLEMENTED` | No email provider implementation/injection was verified. |
| WebSocket messaging | No route/library or end-to-end messaging path found | `NOT_IMPLEMENTED` | In-app notification records are not real-time chat. |
| PostgreSQL | pgx pool and migration runner | `IMPLEMENTED` as repository dependency | Live database reachability/schema state were not inspected. |
| Redis | go-redis dependency and optional cache integration | `PARTIALLY_IMPLEMENTED` | Optional behavior exists in code; production cache service/metrics were not verified. |
| DNS/CNAME for Ultra domains | Ultra domain service and config | `PARTIALLY_IMPLEMENTED` | Source workflow exists; DNS control and end-to-end domain ownership were not verified. |
| Reverse proxy/CDN | Deployment configuration references | `UNVERIFIED` | No production proxy, TLS certificate, or CDN configuration was inspected. |

## Callback and exception paths

`backend/cmd/api/routes.go` registers `/api/payments/webhook/:provider` and `/api/telebirr/webhook`. Middleware may exempt additional path strings for CSRF or geographic blocking, including names that have no corresponding registered route. Exemption does not authenticate a provider or validate a callback. Current Telebirr/CBE services fail closed. The identity callback is a separate flow and must be assessed against its own provider contract.

## Maintenance

When a provider changes, update the source-backed status, supported direction, configuration source, registered paths, security contract, and test evidence. Never infer a live integration from configuration fields, route exemptions, mock adapters, or a provider name.
