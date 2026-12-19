# Cross-Document Validation

**Source:** `validate_docs.py`, current implementation/status registers, and documentation tree

**Review date:** 2026-12-19  
**Scope:** repository Markdown, the 12 documentation pillars, and source references used by current-state registers.

## Current Validation Results

| Check | Evidence and result |
|---|---|
| Documentation structure and inventory | `validate_docs.py` scans repository Markdown files, validates non-empty content, required document metadata, pillar structure, and relative links/anchors. Final counts are recorded in the [document inventory](../12_FINAL_SYSTEM_AUDIT/DOCUMENT_INVENTORY.md) and [audit report](../12_FINAL_SYSTEM_AUDIT/FINAL_COMPLETENESS_REPORT.md). |
| Implementation status | Current capability claims are summarized in the implementation status register. Historical reconnaissance and pre-change matrices are explicitly dated; production and external-provider claims remain subject to live verification. |
| Database state | Migration files are inspected through version 076. The deployed database's migration ledger, schema, and data are not verified by repository documentation checks. |
| Routes and API behavior | Route references are source-checked and indexed in the API register. Static registration does not prove each endpoint's runtime behavior. |
| Tests and build evidence | Only commands recorded in the dated final audit count as executed. Package tests, static checks, frontend checks, and database-backed tests have different scopes. |
| Mermaid | Fenced diagrams and Mermaid headers are checked. Rendering is not validated by the Python documentation validator. |
| External providers | Telebirr/CBE production behavior and SMS delivery are not verified without provider credentials and sandbox/live evidence. |

## Consistency Rules

1. Requirements and business rules link to the authoritative requirement and rule registers rather than duplicating changing details.
2. API and database claims use the master registers and implementation source as their authority; avoid repeating unstable route or object counts.
3. Historical reports retain their original observation date and cannot override current status registers.
4. `IMPLEMENTED` requires evidence of the implemented behavior; an interface, route, migration, or configuration field alone is insufficient.
5. Unknown production state remains `UNVERIFIED`, and unavailable provider dependencies remain `BLOCKED` where they prevent the required capability.

## Limitations

The automated check validates repository structure, links, anchors, metadata, and Mermaid fence/header form. It does not render diagrams, connect to production PostgreSQL, call payment/SMS providers, or prove every route and business path at runtime. Those limits are reported explicitly in the dated final audit.
