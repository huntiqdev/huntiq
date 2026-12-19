# Individual Document Validation

**Source:** documentation review checklist and `validate_docs.py`

**Review date:** 2026-12-19

This is the checklist for reviewing a Markdown file. It is not a claim that every historical file has previously passed every item. The [repository-wide inventory](../12_FINAL_SYSTEM_AUDIT/DOCUMENT_INVENTORY.md) records current review/validation state per file; the [cross-document report](CROSS_DOCUMENT_VALIDATION.md) records what automated checks can establish.

## Review Checklist

| # | Criterion | Evidence to record |
|---|---|---|
| 1 | Title and purpose match the document's scope. | Heading and opening paragraph. |
| 2 | Current implementation claims identify relevant source paths. | Routes, handlers, services, repositories, components, configuration, or migrations. |
| 3 | Status distinguishes source presence from tested/runtime behavior. | Status vocabulary plus test or operational evidence. |
| 4 | Business requirements remain separate from proposed architecture. | Requirement/rule IDs and explicit future-state labels. |
| 5 | API/schema/config details match their authoritative source. | API and database registers plus primary source files. |
| 6 | Gaps, dependencies, failure paths, and security boundaries are stated. | Relevant control, integration, and gap registers. |
| 7 | Terms and status labels agree with the glossary and reader guide. | Cross-document terminology check. |
| 8 | Relative links and anchors resolve. | `validate_docs.py` output. |
| 9 | Diagrams use valid fences and describe current architecture. | Mermaid structural check; renderer verification separately recorded. |
| 10 | The document has a clear owner and an update trigger. | Ownership register. |

## Audit Evidence Limits

The validator detects missing/empty files, metadata and link issues, and Mermaid fence/header problems. It cannot prove source accuracy, render diagrams, connect to a live database, or verify providers/deployed behavior. The 2026-12-19 audit performed focused source checks in high-risk areas and repository-wide structural and stale-claim scans; it does not claim exhaustive sentence-by-sentence source verification for every retained document.
