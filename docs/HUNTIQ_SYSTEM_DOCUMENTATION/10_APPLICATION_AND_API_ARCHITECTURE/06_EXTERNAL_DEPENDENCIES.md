# External Dependencies
**Pillar:** 10 — Application and API Architecture  

**Review date:** 2026-12-19  
**Sources:** `backend/internal/config/config.go`, provider adapters/services, routes, `backend/ai/script.py`, and dependency manifests.

| Dependency | Direction and transport | Configuration/code evidence | Status and limitation |
|---|---|---|---|
| Gemini | Outbound HTTPS from the Python AI engine | `GEMINI_API_KEY`, `GEMINI_MODEL`; stdlib HTTP client | `PARTIALLY_IMPLEMENTED`; runtime availability and behavior not verified. |
| Telebirr | Payment adapter boundary and registered callback path | Provider settings/config fields | `BLOCKED`; adapter fails closed, no official merchant flow verified. |
| CBE | Pending payment adapter boundary | No verified merchant API configuration | `BLOCKED`; no payment operation verified. |
| Chapa | No provider client verified | Some middleware exemption strings may exist | `NOT_IMPLEMENTED`; exemption does not establish a route or integration. |
| AfroMessage | Outbound HTTPS SMS | `AFROMESSAGE_*` server configuration and SMS manager | `PARTIALLY_IMPLEMENTED`; provider account/connectivity/delivery not verified. |
| Ethio Telecom SMS | Provider boundary | SMS service code | `BLOCKED`; methods return integration pending. |
| Fayda/NIDP | Identity provider boundary and callback | `NIDP_*` config and identity code | `PARTIALLY_IMPLEMENTED`; official access and end-to-end verification unverified. |
| PostgreSQL | Pooled TCP using pgx | `DATABASE_URL` or DB settings | Repository-required dependency; live availability/state not inspected. |
| Redis | Optional TCP client | `REDIS_*` settings | Optional code path; production instance not verified. |
| DNS for Ultra domains | DNS lookup/verification code | Ultra domain service and base CNAME config | Source workflow exists; production domain ownership not verified. |
| Reverse proxy/CDN | Inbound TLS/proxy boundary | Deployment templates and config | `UNVERIFIED`; production topology not inspected. |
| Email delivery | No external transport verified | `EmailSender` interface only | `NOT_IMPLEMENTED`; no provider implementation/injection verified. |
| LinkedIn | No OAuth/provider flow verified | No client/routes found | `NOT_IMPLEMENTED`. |
| WebSocket | No realtime transport verified | No route/library found | `NOT_IMPLEMENTED`. |

A callback exemption is a middleware exception only. It does not prove that the route is registered, callback authentication works, or business state can change. Production provider and deployment status must be verified per environment.
