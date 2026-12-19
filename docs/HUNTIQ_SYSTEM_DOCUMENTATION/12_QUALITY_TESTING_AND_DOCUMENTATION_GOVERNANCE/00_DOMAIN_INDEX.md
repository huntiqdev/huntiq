# Pillar 12 — Quality, Testing and Documentation Governance: Domain Index

**Source:** repository-wide audit; `frontend/package.json` scripts; deletion history of test suites

## Purpose

This pillar governs two things: (1) how quality and testing are practiced for the HUNTIQ platform, and (2) how this documentation set itself is validated, registered, and audited. It consolidates the former Pillars 13 (master registers) and 14 (audit and validation) per the structural correction that merged them here.

## Documents in This Pillar

| File/Directory | Description |
|----------------|-------------|
| `01_QUALITY_ASSURANCE_STRATEGY.md` | QA posture after the test-deletion sprint |
| `02_TESTING_ARCHITECTURE/` | Per-test-type documents: unit, integration, API, E2E, concurrency/load, regression, security, accessibility |
| `03_CODE_QUALITY_AND_STANDARDS.md` | Language and layering standards actually followed |
| `04_PERFORMANCE_VALIDATION.md` | Performance evidence and limits |
| `05_COMPATIBILITY_AND_BROWSER_TESTING.md` | Browser compatibility posture |
| `06_LOCALIZATION_AND_LANGUAGE_TESTING.md` | Four-language validation practice |
| `07_RELEASE_ACCEPTANCE_CRITERIA.md` | Release gates used during sprints |
| `08_DOCUMENTATION_STANDARDS.md` | Rules governing this documentation set |
| `09_PARAMETER_DOCUMENTATION_RULES.md` | How parameters/config must be documented |
| `10_MASTER_REGISTERS/` | Master registers: API, business rules, configuration, database objects, dependencies, external integrations, implementation status, parameters, hierarchy, traceability, security controls, technology |
| `11_DOCUMENTATION_VALIDATION/` | Contradiction, coverage, duplication, gap registers and validation automation (`validate_docs.py`) |
| `12_FINAL_SYSTEM_AUDIT/` | Completeness, parameter coverage, technology coverage, traceability, undocumented/unverified feature reports, document inventory, trust/entitlements advancement, and the administration architecture implementation report |
| `13_DOCUMENT_CHANGELOG.md` | Change history of this documentation set |
| `14_PARAMETER_CHANGE_HISTORY.md` | Parameter/config change ledger |
| `15_DOCUMENT_OWNERSHIP_AND_REVIEW.md` | Ownership and review cadence |

## Honesty Rule

Quality documents in this pillar record the **actual** posture: the broad Go/Python/frontend suites were deleted during the master cleanup sprint. Focused tests may be added with later changes; documents distinguish those tests from full-suite coverage and from live integration validation.
