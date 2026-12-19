# Documentation and Evidence Gap Register
**Pillar:** 12 — Quality, Testing and Documentation Governance  
**Source:** current source review, status registers, and unavailable runtime/provider evidence.  

**Review date:** 2026-12-19

| ID | Gap | Current documentation status | Evidence needed to close |
|---|---|---|---|
| G-01 | Production database schema and migration state | Marked unverified; migrations 001–077 cataloged from source. | Query target ledger/schema and run a tested migration/restore procedure. |
| G-02 | Telebirr production payments | Explicitly blocked; adapter fails closed. | Official merchant contract/credentials, provider auth/query/callback, reconciliation, end-to-end test. |
| G-03 | CBE payments | Explicitly blocked. | Official merchant API contract/credentials and tested adapter. |
| G-04 | Payment refund execution and settlement reconciliation | Current internal case/approval records documented; external money movement absent. | Provider-supported APIs, event reconciliation, audit and dispute tests. |
| G-05 | SMS delivery operation | AfroMessage adapter documented as partial. | Merchant account, production secrets, connectivity/delivery evidence, failure/retry workflow. |
| G-06 | Production administrator identities and permissions | No roster is asserted; former credential note replaced. | Review live identity system with authorized owner; rotate previously exposed credentials. |
| G-07 | Global session and geographic database enforcement | Source/migrations/test references documented; live state unknown. | PostgreSQL migration and object-scope integration tests. |
| G-08 | Broad high-risk approvals and task assignment | Refund action has a consuming approval; general task assignment and other consuming operations remain incomplete. | Domain handlers, policy governance UI, assignment/SLA engine and tests. |
| G-09 | Production media storage and file security | Local handler/validation documented; durable object storage and scanning unverified. | Storage architecture, ACL, malware scan, retention and recovery tests. |
| G-10 | Account deletion and data retention | Current gaps identified. | Approved policy and tested deletion/retention workflows. |
| G-11 | Messaging, email, and push delivery | Persisted records/interfaces do not prove delivery; WebSocket/email provider absent. | Implement/verify channel providers, authorization, retry, privacy and delivery status. |
| G-12 | Load and performance targets | No approved SLO or load result found. | Approved target and production-like benchmark report. |
| G-13 | Backup and disaster recovery | Procedures documented; no restore evidence available. | Record backup run and successful isolated restore plus RPO/RTO. |
| G-14 | Monitoring/alerting/tracing | Some health/log code exists; deployed pipelines unverified. | Deployment evidence, alert tests, retention and ownership. |
| G-15 | Browser, accessibility, localization coverage | Source/UI exists; broad browser/accessibility evidence missing. | Critical journey/browser/device/a11y test reports. |
| G-16 | LinkedIn integration | Correctly labeled not implemented. | Approved product decision/provider app and end-to-end implementation if required. |

Use the status vocabulary in the [reader guide](../../00_DOCUMENTATION_README.md). Gaps are not implied completion commitments.
