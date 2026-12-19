# Administration Audit — Current Evidence and Open Gaps

**Review date:** 2026-12-18  
**Source:** Checked-in frontend pages, Go/Fiber routes, admin services/middleware, migrations, and available tests. No production database or live administrator inventory was accessed.

## Current architecture

HUNTIQ has six named console experiences and a shared Finance workspace within one Next.js application and one backend identity system. A portal is a navigation/workspace boundary; it is not an independent authentication or authorization system. Backend permissions and applicable scopes must authorize every protected operation.

The current implementation adds passkey-authenticated admin sessions, restricted first-passkey enrollment, global session authority, geographic assignments for a limited set of operations, and high-risk approval records. These controls are represented in migrations 066–076 and are not confirmed applied in any live database. The six console experiences are Executive, Security, Platform, Operations, Moderation, and Support; Finance is a separate workspace within `/admin`.

## Verified limitations and unresolved issues

| ID | Finding | Evidence and impact | Status |
|---|---|---|---|
| ADM-01 | Production admin identities, role assignments, active status, and passkey enrollment are unknown. | No production account inventory or database access in this review. Do not rely on the former local credential roster. | `UNVERIFIED` |
| ADM-02 | Migration rollout and PostgreSQL authorization behavior are unverified. | Current source depends on migrations 066–076 for scopes, session method, approvals, and payment review. | `UNVERIFIED` |
| ADM-03 | Regional scope support is limited to explicitly allowlisted handlers. | Other region-scoped operations fail closed; staff cannot assume broad regional console access. | `PARTIALLY_IMPLEMENTED` |
| ADM-04 | The approval record engine is not a general task/approval platform. | Refund processing consumes its matching approval; broader financial, identity, role, restriction, security, and destructive operations are not all wired to consuming handlers. | `PARTIALLY_IMPLEMENTED` |
| ADM-05 | Finance is not a ledger, settlement, escrow, or payout system. | Forecasts and transaction/refund records do not verify provider money movement. | `PARTIALLY_IMPLEMENTED` |
| ADM-06 | Browser passkey setup/recovery, mobile layout, and role-specific page workflows were not exercised. | Source-level guards and unit tests do not establish browser behavior. | `UNVERIFIED` |
| ADM-07 | Task assignment, reassignment, escalation/SLA processing, Automation Control Center, and policy editing UI are absent. | No corresponding central service/workspace was found in the checked-in implementation. | `NOT_IMPLEMENTED` |
| ADM-08 | Operational security monitoring and incident case management are incomplete. | The Security Console does not prove a deployed SOC telemetry, alert, evidence, or incident response pipeline. | `PARTIALLY_IMPLEMENTED` |

## Authorization terms

| Term | Meaning |
|---|---|
| Portal | A named user-interface workspace. |
| Role | A staff classification used to derive or group permissions. |
| Permission | A server-checked action or resource capability. |
| Scope | A bound on which records an otherwise permitted action can reach. |
| Task assignment | An allocation of work to a staff member or team; a general assignment engine is not implemented. |
| Approval | A separate auditable decision record; it does not grant permission or scope by itself. |

The one-central-physical-office assumption in Addis Ababa and city-based virtual assignment are business assumptions, not verified office or active staff records. See the [business rules](docs/HUNTIQ_SYSTEM_DOCUMENTATION/01_BUSINESS_AND_PRODUCT_ARCHITECTURE/05_BUSINESS_RULES_AND_CONSTRAINTS.md) and [administration implementation report](docs/HUNTIQ_SYSTEM_DOCUMENTATION/12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/12_FINAL_SYSTEM_AUDIT/ADMINISTRATION_ARCHITECTURE_IMPLEMENTATION_REPORT.md).

## Historical note

A reconnaissance-only report dated 2026-12-10 described the earlier frontend state and listed direct-page access and role-label defects. Those findings are retained only as historical context; they are not asserted as current without rechecking the current page and API. This document replaces the old account-count and credential claims with source-backed open gaps.
