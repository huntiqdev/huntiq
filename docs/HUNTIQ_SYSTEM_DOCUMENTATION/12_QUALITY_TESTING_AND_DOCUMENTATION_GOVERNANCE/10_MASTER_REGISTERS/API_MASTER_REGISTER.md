# API Master Register

**Review date:** 2026-12-19  
**Source:** `backend/cmd/api/routes.go` and handler route-registration methods. No fixed total is maintained.

This index groups route families; it is not a generated OpenAPI contract. Exact method, path, middleware, and conditional registration must be checked against source. A route registration proves neither integration availability nor successful business behavior.

| Family | Prefix or examples | Common access posture | Important limitation |
|---|---|---|---|
| Public catalog and discovery | `/api/products`, `/categories`, `/classification`, `/locations`, `/attributes`, `/banners` | Public or optional auth, with route-specific limits | Listing visibility and seed-data coverage need runtime verification. |
| Auth and identity | `/api/auth/*`, `/api/identity/*`, legacy buyer/seller flows | Mixed public/authenticated; OTP/rate-limit gates | Provider delivery and full recovery flow are not production-verified. |
| Seller and buyer | `/api/seller/*`, `/api/buyer/*`, `/api/orders` | Authenticated role-specific group or public/optional auth on selected order path | Enquiry is not a transaction or settlement. |
| Membership and contact privacy | `/api/membership/*`, `/api/entitlements/me`, `/api/contact-*` | Mixed, owner-scoped | Paid entitlements depend on verified payment; migration rollout unverified. |
| Payments and finance | `/api/payments/*`, `/api/wallet/*`, `/api/transactions` | Mixed; owner/admin permission gates | Telebirr/CBE production adapters fail closed; simulator is development-only. |
| Admin authentication and governance | `/api/admin/passkeys/*`, `/api/admin/approvals*`, `/api/admin/approval-policies` | Passkey/session/scope plus action permission | Approval record does not execute its target operation. |
| Admin operations | `/api/admin/*` | Passkey session, scope/geographic authorization, route-specific permission/portal checks | Regional coverage is limited and fails closed elsewhere. |
| Payment investigation | `/api/admin/payments/verification-cases*` | Finance investigation/verification permissions | Human evidence workflow; no automated provider query is connected. |
| Development test tools | `/api/admin/development/otp*`, `/api/admin/development/payments*` | Conditionally registered; development flags, passkey, test database/account and permission gates | Not production OTP access or payment proof. |
| Ultra and organizations | `/api/ultra/*`, `/api/organizations/*` | Authenticated plus ownership/workspace checks | Route presence does not establish every planned enterprise feature is fulfilled. |
| AI | `/api/ai/chat`, `/translate`, `/health` | Optional/none as registered; rate-limited where configured | Runtime provider configuration and response quality unverified. |
| Upload | `/api/upload/*` | Authenticated with upload validation/limits | Production object storage and malware scanning not established. |

See [Pillar 10 Endpoint Register](../../10_APPLICATION_AND_API_ARCHITECTURE/04_API_ARCHITECTURE/ENDPOINT_REGISTER.md) for endpoint summaries and route source notes. Update that register when routes or middleware change.
