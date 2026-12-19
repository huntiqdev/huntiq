# Business Risks and Assumptions
**Pillar:** 01 — Business and Product Architecture  
**Source:** repository status, provider adapters, and administration/security audit records.  

**Review date:** 2026-12-19

## Current risks

| Risk or unknown | Severity | Evidence and response |
|---|---|---|
| Production payment provider is unavailable | Critical | Telebirr and CBE adapters fail closed. Keep live payment and paid entitlement activation disabled until official merchant integration and end-to-end verification. |
| Migration rollout and live schema state are unknown | Critical | Repository contains migrations through 077, but no live ledger was inspected. Verify a disposable chain and the intended deployment target before rollout. |
| Administrator production identities and passkey enrollment are unknown | High | No production admin inventory was accessed. Rotate any credentials previously stored in the repository and provision accounts through the authoritative system. |
| Manual payment references may be mistaken for proof | High | Store them as claims; require independent provider/settlement evidence and authorized review before activation. |
| Regional authorization has limited query coverage | High | Scope middleware denies non-allowlisted operations. Do not assign broad regional duties until every query is scoped and tested. |
| Phone/SMS and OTP delivery is provider-dependent | High | Provider code exists; merchant credentials/connectivity and complete delivery path are not verified. |
| Contact, identity, and uploaded media expose personal data | High | Contact privacy controls exist; complete public response, file access, retention, and deletion coverage needs verification. |
| Operational backups, observability, and capacity evidence are absent | High | No restore test, deployed alert pipeline, or load test was inspected. Define SLOs and record exercises before capacity claims. |
| Buyer/seller transactions are not provider-settled by HUNTIQ | High | Enquiries and party-declared completion are not proof of sale, rent, escrow, or settlement. State this in product language. |
| Single-region office assumption may be confused with staff scope | Medium | Addis Ababa is an assumed central physical office; city assignments are virtual operational scope, not branch offices. Confirm the business decision before operational use. |

## Assumptions requiring approval or evidence

- Users primarily operate with supported Ethiopian phone formats; this is a code validation constraint, not evidence about all users.
- City-first location selection is a product requirement; data coverage and coordinate completeness vary.
- Production deployment uses a trusted TLS-terminating reverse proxy only if the deployment configuration actually provides it.
- The approved staffing model and physical-office count were not independently confirmed.

See the [business decision register](14_BUSINESS_DECISION_REGISTER.md), [security audit](../08_SECURITY_AND_COMPLIANCE/SECURITY_AUDIT_AND_REMEDIATION_STATUS.md), and [final audit report](../12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/12_FINAL_SYSTEM_AUDIT/FINAL_COMPLETENESS_REPORT.md).
