# Individual Document Validation

**Source:** documentation standards in `08_DOCUMENTATION_STANDARDS.md`; authoring review of every file in this tree

## Per-Document Acceptance Checklist

Each document in the completed set was written and reviewed against this checklist:

| # | Criterion | How Verified |
|---|-----------|--------------|
| 1 | Opens with a top-level `# Title` matching the file's subject | Authoring review |
| 2 | Contains a `**Source:**` citation block naming concrete source files, **or** the equivalent registration header used across earlier-authored pillars (`**Document ID:**`/`**Pillar:**`/`**Status:**`/`**Reviewed:**`) with evidence anchors (e.g., `## Evidence`, grep/search citations, code excerpts) in the document body | Authoring review |
| 3 | States only claims traceable to code, migrations, config, manifests, or committed fix history | Claim-by-claim trace during writing |
| 4 | Uses the fixed status vocabulary (✅/⚠️/❌) when asserting capability presence | Authoring review |
| 5 | Names concrete values (versions, limits, endpoints, enum members) rather than impressions | Authoring review |
| 6 | Documents gaps/defects where applicable instead of omitting them | Cross-check against the gap and defect registers |
| 7 | Uses tables for enumerations and one term per concept | Style review |
| 8 | Cross-references other documents by real relative paths within the tree | Reference check |
| 9 | Carries substantive content — no placeholder stubs | Validator script (empty-file check) plus content review |
| 10 | Registers any new/changed parameter, route, schema object, or integration in the master registers | Register cross-check |

## Validation Outcomes Recorded

| Outcome | Count/Status |
|---------|--------------|
| Documents authored to checklist | Entire tree (all pillars complete) |
| Placeholder/empty documents tolerated | 0 |
| Contradictions carried without resolution | 0 (one drift — Gemini model default — is explicitly registered, contradiction C-01) |
| Documents relying purely on future design without status marking | 0 (future-oriented sections are labeled as recommended/not implemented) |

## Re-Validation Triggers

Any change touching `backend/cmd/api/routes.go`, `backend/internal/config/config.go`, `backend/ai/policy.json`, migration files, dependency manifests, or frontend locale files requires re-validating the affected documents against checklist items 3–6 and updating the relevant registers in the same change.
