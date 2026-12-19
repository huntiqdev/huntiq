# Business Decision and Assumption Register

**Document ID:** DOC-01-14  
**Pillar:** 01 — Business and Product Architecture  
**Status:** PARTIALLY_IMPLEMENTED  
**Reviewed:** 2026-12-19  
**Evidence:** Current worktree routes, services, models, checked-in migrations, and explicit product/operating assumptions

This register separates source-backed implementation from approved product direction and unverified deployment facts. It replaces earlier decisions that described outdated or unimplemented behavior as current policy.

| Decision or assumption | Current evidence | Status and boundary |
|---|---|---|
| HUNTIQ is a listing and central-enquiry platform | Sale, rent, and announcement listings use shared product/discovery and enquiry structures. | `PARTIALLY_IMPLEMENTED`; enquiries do not establish sale, lease, delivery, checkout, or settlement. |
| No goods escrow or seller settlement | No verified buyer checkout, escrow, or marketplace seller payout path was found. | `NOT_IMPLEMENTED`; internal transaction and wallet records do not imply custody of funds. |
| Membership uses progressive tiers | Membership service validates `normal → gold → premium → ultra` transitions and plan requirements. | `PARTIALLY_IMPLEMENTED`; production paid activation depends on verified provider evidence or a supported authorized path. |
| Development payment simulation is isolated | Route/service flags, test-account allowlisting, and isolated-database checks gate the simulator. | `IMPLEMENTED` within its development/test boundary; it moves no money. Runtime environment isolation must be confirmed. |
| Telebirr and CBE are intended payment providers | Adapter boundaries exist but fail closed pending official merchant integration and end-to-end verification. | `BLOCKED`; no live processing or market-share rationale is asserted here. |
| Marketplace seller and buyer access are role-gated | API route groups require `seller` or `buyer`; checked-in uniqueness is per `(phone, role)`. | `PARTIALLY_IMPLEMENTED`; this is not a single shared account per phone across every role. |
| Marketplace sessions are not purely stateless | Access JWTs coexist with server-tracked refresh/session records and last-login-wins enforcement code. | `PARTIALLY_IMPLEMENTED`; database concurrency and complete route coverage need further verification. |
| Admin access uses central authentication and authorization | Admin sessions/passkey flows, permissions, and geographic scope middleware are shared across admin routes. | `PARTIALLY_IMPLEMENTED`; active staff assignments and production rollout were not inspected. |
| High-risk approvals separate request and decision | Approval records enforce distinct actors for configured policies; only selected domain actions consume approvals. | `PARTIALLY_IMPLEMENTED`; approval records do not automatically execute arbitrary actions. |
| Classification uses domain-specific taxonomy systems | Seeded classification data and category services cover product, service, employment, gig, medical, opportunity, and property domains. | `IMPLEMENTED` for the data-driven taxonomy path; this does not implement specialized fulfillment for each domain. |
| City-first location model | The canonical location hierarchy and discovery requirements use city as the primary operating/discovery anchor with parent-region context. | Product/operating requirement; coverage and enforcement across all queries remain `PARTIALLY_IMPLEMENTED`. |
| One central physical office in Addis Ababa | Approved operating assumption: city-based staff assignments are virtual scope; they do not imply regional physical offices. | Requirement/assumption only; actual office premises and deployment are not verified by repository evidence. |
| Product localization targets four languages | Frontend dictionaries and localized taxonomy/location data include English, Amharic, Oromo, and Tigrinya. | `PARTIALLY_IMPLEMENTED`; complete page and content translation coverage is not verified. |
| Phone validation targets Ethiopian numbers | Auth and OTP validation use Ethiopian phone formats. | `IMPLEMENTED` as input validation; this is not evidence of a broader nationality policy or provider delivery. |
| Development OTP tooling is restricted | Console routes require development mode plus explicit enablement; service checks permission, test-account allowlist, and database isolation. | `IMPLEMENTED` within isolated development; production OTP values are not an admin feature. |

For current capability detail, use the [implementation status register](../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/10_MASTER_REGISTERS/IMPLEMENTATION_STATUS_REGISTER.md), [business rules](05_BUSINESS_RULES_AND_CONSTRAINTS.md), and [system glossary](../00_SYSTEM_GLOSSARY.md).
