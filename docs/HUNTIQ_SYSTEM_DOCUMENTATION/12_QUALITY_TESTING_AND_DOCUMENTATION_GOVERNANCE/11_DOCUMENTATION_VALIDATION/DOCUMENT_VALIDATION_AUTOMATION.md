# Document Validation Automation

**Source:** `12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/11_DOCUMENTATION_VALIDATION/validate_docs.py`

## Validator Purpose and Location

The documentation set ships an automated validator at `validate_docs.py` inside this directory. It is the executable floor for structural documentation quality, complementing the manual cross-document validation recorded in `CROSS_DOCUMENT_VALIDATION.md`.

**Status note:** this file was previously an empty placeholder (any earlier "PASS" was vacuous). It now implements real checks and returns exit code 1 on failure.

## Implemented Validation Checks

| Check | Failure Condition |
|-------|-------------------|
| Structure | Anything other than exactly 12 numbered pillar directories, or any pillar missing `00_DOMAIN_INDEX.md` |
| Non-empty content | Any discovered repository Markdown file whose stripped content is under 200 characters |
| Documentation metadata | A documentation-tree file with neither a `**Source:**` block nor a `**Document ID:**`/`**Pillar:**` registration header in its opening lines |
| Relative links and anchors | Markdown relative links that escape the repository or do not resolve to an existing file/heading. Links to source files elsewhere in the repository are allowed. |
| Mermaid fence syntax | Any mermaid code fence that is unbalanced or whose first line is not a known diagram keyword (flowchart, graph, sequenceDiagram, erDiagram, stateDiagram, classDiagram, journey, gantt, mindmap, timeline, pie) |
| Status drift | Root master index still marking pillars "In Progress" after documented completion |

Run it with:

```bash
python3 docs/HUNTIQ_SYSTEM_DOCUMENTATION/12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/11_DOCUMENTATION_VALIDATION/validate_docs.py
```

## Rendering Posture (Honest Boundaries)

| Aspect | Status |
|--------|--------|
| Mermaid syntax-level checks | ✅ Implemented (fence balance + diagram keyword) |
| Mermaid rendering | ❌ NOT_VALIDATED — no renderer installed in this environment; do not claim rendered output |
| PlantUML / Graphviz / D2 / BPMN / OpenAPI / DBML validation | ❌ NOT_VALIDATED — no such sources or tooling present in the documentation tree to validate |

## Standing in the Pipeline

| Aspect | Status |
|--------|--------|
| Runnable locally on demand | ✅ |
| Wired into CI alongside the frontend build workflow | ❌ not configured |
| Content-level semantic checks (claim verification) | ❌ manual discipline per `08_DOCUMENTATION_STANDARDS.md` |

## Recommended Extension Path

1. Add a CI step executing the validator on every push touching `docs/`.
2. When a Mermaid renderer becomes available (GitHub/GitLab rendering or `mmdc`), promote fence checks to render checks and record real render results.
3. Optionally assert registry files remain non-empty and that every pillar `00_DOMAIN_INDEX.md` links to all sibling documents.

## Diagram Fence Count (Clarified)

The current repository scan finds **35 Mermaid fences across 19 documentation files**. This includes 14 diagrams in three final-audit/reconnaissance reports; excluding those reports leaves 21 fences across 16 content documents. The Pillar 09 ERD document contains five diagrams. Rendering remains `NOT_VALIDATED`; these counts only describe fenced source blocks.
