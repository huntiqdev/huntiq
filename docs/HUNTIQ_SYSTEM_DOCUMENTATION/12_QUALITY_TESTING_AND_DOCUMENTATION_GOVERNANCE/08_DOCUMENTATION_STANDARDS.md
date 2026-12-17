# Documentation Standards

**Source:** structure of `docs/HUNTIQ_SYSTEM_DOCUMENTATION/`, master index and reconnaissance documents, validator at `11_DOCUMENTATION_VALIDATION/validate_docs.py`

## Structural Standards

| Rule | Statement |
|------|-----------|
| Single root | All documentation lives under `docs/HUNTIQ_SYSTEM_DOCUMENTATION/` |
| Twelve pillars | Numbered `01_BUSINESS_AND_PRODUCT_ARCHITECTURE` through `12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE`; the former registers/audit pillars were merged into pillar 12 |
| Root documents | `00_MASTER_INDEX.md`, `00_DOCUMENTATION_README.md`, `00_SYSTEM_GLOSSARY.md`, plus `00_EXISTING_DOCUMENTATION_RECONNAISSANCE.md` record the pre-existing documentation landscape |
| Domain indices | Every pillar opens with `00_DOMAIN_INDEX.md` describing the pillar's scope and file inventory |
| Numbered sections | Sub-directories use numbered prefixes to impose reading order |

## Content Standards

| Rule | Enforcement |
|------|-------------|
| Source-cited claims | Every document opens with a **Source:** block naming the files it is derived from, or the equivalent registration header (`**Document ID:**`/`**Pillar:**`/`**Status:**`/`**Reviewed:**`) with in-body evidence anchors — both formats satisfy the citation rule |
| Implemented vs. planned | Explicit status markers (✅ implemented, ⚠️ partial/stub, ❌ absent) — never blend future design into present capability |
| No invented features | Documents may only describe behavior traceable to code, migrations, configuration, or committed history |
| Named specifics | Tables carry concrete values (versions, limits, endpoints, enum values) rather than qualitative impressions |
| Honest gaps | Missing capabilities are documented as gaps with consequences, not omitted |
| Traceability anchors | Cross-references use relative paths into this documentation tree |
| Validator compliance | Files must pass `validate_docs.py` checks (non-empty content; expected structural coverage) |

## Language and Style

- Plain declarative sentences; one idea per sentence; tables preferred for enumerations.
- Terminology consistency: one term per concept (e.g., "listing" for product records; "pillar" for top-level documentation domains).
- Status vocabulary fixed across all pillars: implemented / partial / stub / absent.

## Change Discipline

- Any change that alters routes, parameters, schema objects, or dependencies must update the affected master register in `10_MASTER_REGISTERS/` in the same change.
- Contradictions found between documents are resolved in the source code's favor and logged in `11_DOCUMENTATION_VALIDATION/CONTRADICTION_REGISTER.md`.
- Documentation state changes are appended to `13_DOCUMENT_CHANGELOG.md`.
