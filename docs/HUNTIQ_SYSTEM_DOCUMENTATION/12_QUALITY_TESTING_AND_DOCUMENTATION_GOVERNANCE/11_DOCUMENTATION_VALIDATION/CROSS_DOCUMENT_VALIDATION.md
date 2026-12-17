# Cross-Document Validation

**Source:** the full documentation tree under `docs/HUNTIQ_SYSTEM_DOCUMENTATION/`

## Validation Performed

The completed documentation set was cross-checked for internal consistency using these rules:

| Check | Method | Result |
|-------|--------|--------|
| Route facts agree everywhere | Endpoint counts, auth gates, limiter values compared across Pillar 10 API documents, Pillar 08 security docs, and the Pillar 12 API master register | Consistent (~394 routes, 29 handlers, limiter families match) |
| Parameter values agree | Env defaults, policy values, limiter ceilings compared across the configuration register, master parameter register, Pillar 10 config doc, Pillar 07 AI docs | Consistent except the recorded Gemini model drift (contradiction C-01, logged) |
| Schema facts agree | Table/enum/view/trigger counts compared across Pillar 09 documents and the database object register | Consistent (61 tables, 22+ views, 20 triggers, 65 migrations) |
| Implementation status agree | Status markers compared across pillar indexes, implementation status register, integration register | Consistent; stubs (Chapa/CBE/NIDP) and gaps (monitoring/backups/tests) marked uniformly |
| Known defects consistent | The three defects appear identically in Pillar 02/08/11/12 registers | Consistent (BR-21/22/23 phrasing) |
| Cross-references resolve | Relative references between documents follow the real tree structure (12 pillars, registers/audit merged into pillar 12) | Verified against directory layout |
| Terminology stable | Single term per concept enforced (listing, pillar, tier, workspace, engine) | Enforced during final write pass |

## Validation Principles Applied

1. Numbers repeated in multiple documents were traced to a single source anchor (routes.go, config.go, policy.json, migrations, package manifests) and copied verbatim.
2. Where a second document summarizes a fact, it links to the detailed owner document instead of restating divergent values.
3. Contradictions that could not be resolved by tracing were registered in the contradiction register rather than silently resolved.

## Residual Risk

Documentation was authored against the current branch state; any code change after this set's completion can reintroduce divergence until the change discipline (`08_DOCUMENTATION_STANDARDS.md`) is followed. The validator script remains the automated floor for structural validation.
