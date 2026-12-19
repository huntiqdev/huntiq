# External Integration Register

**Pillar:** 06  
**Review date:** 2026-12-19  

| Integration | Status | Purpose and evidence | Limit |
|---|---|---|---|
| Google Gemini | `PARTIALLY_IMPLEMENTED` | Python engine and Go AI service call boundary. | Runtime credential, availability, and safety/quality verification unavailable. |
| Telebirr | `BLOCKED` | Payment adapter, legacy service, provider config, routes. | Current adapters fail closed; no genuine merchant flow verified. |
| CBE | `BLOCKED` | Pending adapter boundary. | No working integration or merchant contract verified. |
| Chapa | `NOT_IMPLEMENTED` | No adapter/client verified. | Webhook exemption text is not an implementation. |
| AfroMessage SMS | `PARTIALLY_IMPLEMENTED` | `AfroMessageProvider` can send when selected and configured. | No merchant account, external connectivity, or delivery result verified. |
| Ethio Telecom SMS | `BLOCKED` | Provider boundary exists. | Current implementation returns integration pending. |
| Fayda/NIDP | `PARTIALLY_IMPLEMENTED` | Identity provider services and callback path exist. | Official provider access and production verification not established. |
| LinkedIn OAuth/matching | `NOT_IMPLEMENTED` | No OAuth/import flow found. | Category/social links are not integration. |
| Email | `NOT_IMPLEMENTED` | `EmailSender` interface exists. | No provider implementation/injection verified. |
| WebSocket/chat | `NOT_IMPLEMENTED` | No server/client messaging flow found. | Notification records are separate. |
| Redis | `PARTIALLY_IMPLEMENTED` | Optional cache dependency. | Production instance and cache operation unverified. |

The full cross-domain register is [Pillar 12 External Integration Register](../../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/EXTERNAL_INTEGRATION_REGISTER.md). Payment-specific details are in [Pillar 05](../../05_FINANCIAL_AND_PAYMENT_SYSTEM/02_PAYMENT_PROCESSING/PAYMENT_PROVIDER_INTEGRATIONS.md).
