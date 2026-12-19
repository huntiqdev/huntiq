# Requirements Traceability Matrix
**Pillar:** 12 — Quality, Testing and Documentation Governance  

**Review date:** 2026-12-19  
**Authority:** Functional and non-functional requirement details reside in Pillar 01; this matrix links requirements to source and verification limits.

| Requirement range | Capability | Source anchors | Status/verification |
|---|---|---|---|
| FR-AUTH-001–002 | Account, recovery, OTP, sessions | Auth/OTP/SMS/session services; migrations 023/045/068 | Partial; provider delivery and DB rollout unverified. |
| FR-PROFILE-001 | Profile and contact settings | Membership/contact privacy handlers; migration 067 | Partial; browser/DB behavior unverified. |
| FR-MEM-001 | Tiers and entitlements | Membership/identity/payment services; migrations 011/052/053/058 | Partial; genuine payment activation blocked. |
| FR-LIST-001–003 | Sale, rent, services, jobs, announcements | Product/seller/classification handlers; listing schemas | Partial; specialized fulfillment not implied. |
| FR-BROKER-001 | Buyer/renter enquiries | Buyer/seller handlers; migration 022 | Partial; enquiry does not prove completed transaction. |
| FR-SEARCH-001 | Search and filtering | Product/category/location handlers; search migrations | Partial; relevance/performance unmeasured. |
| FR-TAX-001 | Category hierarchy and classification | Classification/category handlers; migrations 042–064 | Partial; live seed completeness unverified. |
| FR-LOC-001 | City-first location | Location services; migrations 020/069/070 | Partial; data and migration rollout unverified. |
| FR-CONTACT-001 | Privacy-aware contact request | Contact privacy handler/service; migration 067 | Partial; live migration/browser test absent. |
| FR-MEDIA-001 | Upload and listing media | Upload handler, validation, frontend uploader | Partial; durable production storage/security unverified. |
| FR-NOTIFY-001 | In-app and outbound notifications | Notification/SMS services; migration 021 | Partial; persisted records do not prove delivery. |
| FR-REF-001 | Referrals and rewards | Referral/wallet services; migration 028 | Partial; concurrency and payout unverified. |
| FR-PAY-001 | Membership/listing payment | Payment service/adapters; migrations 046/074–076 | Simulator implemented for test only; real providers blocked. |
| FR-FIN-001 | Finance/refund/transaction records | FPA/admin/payment services; migrations 016/029/033/073/076 | Partial; not a ledger/escrow/provider refund system. |
| FR-AI-001 | Assistant/classification/translation | `internal/ai`, `backend/ai`, AI handler | Partial; runtime credentials and evaluation unverified. |
| FR-INT-001 | LinkedIn login/import | Route and client inventory | Not implemented. |
| FR-ADMIN-001 | Admin portals, permissions, scopes, approvals | Admin services/middleware; migrations 044/066–073 | Partial; production rollout and broad scope/approval coverage unverified. |
| FR-MOD-001 / FR-SUPPORT-001 | Moderation, appeals, customer support | Admin and buyer handlers; migrations 002/003/032 | Partial; complete case/ticketing workflows absent. |
| FR-REPORT-001 | Admin and finance reporting | Admin analytics/FPA services | Partial; live-data correctness not comprehensively verified. |
| FR-INT-002 | External provider management | Config and provider services/adapters | Partial/blocked by provider; see integration register. |
| NFR-SEC-01–07 | Security and privacy controls | Middleware, services, migrations, security control register | Source evidence varies; no production control is marked verified. |
| NFR-PERF-01–03 / NFR-SCALE-01 | Performance and scalability | Index migrations and application code | No approved numeric targets or load-test result found. |
| NFR-REL-01–03 | Reliability, recovery, observability | Provider/worker/database code and operational docs | Backup restore and deployed alert/recovery behavior unverified. |
| NFR-USE-01–02 / NFR-MAINT-01 / NFR-COMP-01 | Usability, localization, maintainability, compatibility | Frontend, tests, dependency manifests | Partial; accessibility/browser coverage incomplete. |

See [Functional Requirements](../../01_BUSINESS_AND_PRODUCT_ARCHITECTURE/04_BUSINESS_REQUIREMENTS.md), [NFR Specification](../../01_BUSINESS_AND_PRODUCT_ARCHITECTURE/13_NON_FUNCTIONAL_REQUIREMENTS.md), and [Implementation Status Register](IMPLEMENTATION_STATUS_REGISTER.md).
