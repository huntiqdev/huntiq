# Documentation Standards

**Pillar:** 12 — Quality, Testing and Documentation Governance  
**Status:** GOVERNANCE_GUIDANCE — the validator enforces structural checks, but semantic accuracy and source coverage require review.  
**Sources:** `docs/HUNTIQ_SYSTEM_DOCUMENTATION/`, `11_DOCUMENTATION_VALIDATION/validate_docs.py`, repository Markdown inventory

## Scope and Structure

`docs/HUNTIQ_SYSTEM_DOCUMENTATION/` contains 12 numbered pillars plus root indexes and audit registers. The repository also has Markdown files outside that tree; the repository-wide inventory records them. Domain indexes and numbered directories provide navigation but are not technical validation.

The validator checks structural requirements such as non-empty content, expected metadata/coverage, repository-relative links and anchors, and Mermaid fence/header form. It does not verify that claims match code, render Mermaid, run the application, or validate production state.

## Content Rules

- Use the implementation statuses required by the master audit: `IMPLEMENTED`, `PARTIALLY_IMPLEMENTED`, `IN_PROGRESS`, `PLANNED`, `NOT_IMPLEMENTED`, `BLOCKED`, `UNVERIFIED`, `DEPRECATED`, and `REMOVED`.
- Cite implementation sources for material claims and give a review date when the claim can drift.
- Distinguish source/configuration evidence from a successful test, live provider operation, or production state.
- Separate current behavior, known limits, planned work, and evidence still needed.
- Prefer exact paths, settings, routes, and values when they have been checked; do not invent totals or runtime guarantees.
- Link to an authoritative document rather than duplicating policy across several pages.

## Change and Validation Guidance

When a code change alters a route, parameter, schema, dependency, workflow, or control, review the affected domain documents and registers. Record material contradictions and documentation changes. Run the documentation validator after edits; validator success proves structural/link checks only. No automated process enforces all content rules in this page.
