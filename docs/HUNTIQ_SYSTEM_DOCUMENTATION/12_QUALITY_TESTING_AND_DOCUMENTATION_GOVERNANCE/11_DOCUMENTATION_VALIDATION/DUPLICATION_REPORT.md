# Documentation Duplication and Authority Map
**Pillar:** 12 — Quality, Testing and Documentation Governance  
**Source:** current documentation ownership map.  

**Review date:** 2026-12-19

## Authoritative ownership

| Topic | Authoritative document | Other documents should |
|---|---|---|
| Functional behavior/status | `01_BUSINESS_AND_PRODUCT_ARCHITECTURE/04_BUSINESS_REQUIREMENTS.md` | Link by FR identifier and add domain-specific detail only. |
| Business rule meaning | `01_BUSINESS_AND_PRODUCT_ARCHITECTURE/05_BUSINESS_RULES_AND_CONSTRAINTS.md` | Reference BR identifier; do not redefine transaction/payment meaning. |
| Non-functional targets/evidence | `01_BUSINESS_AND_PRODUCT_ARCHITECTURE/13_NON_FUNCTIONAL_REQUIREMENTS.md` | Link requirement IDs and record domain-specific test results. |
| Current capability state | Pillar 12 `IMPLEMENTATION_STATUS_REGISTER.md` | State only local status and link to the register. |
| API paths/middleware | Pillar 10 `ENDPOINT_REGISTER.md` plus Go route source | Keep examples to real endpoint definitions. |
| Schema definitions | Pillar 09 `COMPLETE_SCHEMA_REGISTER.md`, `TABLE_CATALOG.md`, and SQL migrations | Avoid parallel full table/type lists. |
| Payment provider state | Pillar 05 `PAYMENT_PROVIDER_INTEGRATIONS.md` and Pillar 12 integration register | Do not claim live provider behavior based on route/config existence. |
| Admin architecture | Pillar 12 `ADMINISTRATION_ARCHITECTURE_IMPLEMENTATION_REPORT.md` | Explain local portal/workspace duties and link to shared model. |
| Security control evidence | Pillar 08 security audit and Pillar 12 security control register | Mark source implementation separately from verification. |

## Duplicated historical material

The 2026-12-10 reconnaissance and changelog preserve historical repository counts. The Payment/OTP baseline matrix preserves pre-change observations. Keep these documents clearly dated and refer readers to current status registers. The root admin credential file has been replaced by a safe handling notice; it must not become an account/secret roster again.

## Consolidation decisions

No documents were deleted or consolidated in this pass. Existing detailed domain pages remain where they have a distinct subject; duplicated current-state assertions were redirected to authoritative registers.
