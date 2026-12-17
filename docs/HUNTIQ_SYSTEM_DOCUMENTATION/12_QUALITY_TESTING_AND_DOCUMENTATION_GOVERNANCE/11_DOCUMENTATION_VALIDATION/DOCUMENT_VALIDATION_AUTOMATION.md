# Document Validation Automation

**Source:** `12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/11_DOCUMENTATION_VALIDATION/validate_docs.py`

## Validator Purpose and Location

The documentation set ships an automated validator at `validate_docs.py` inside this directory. It is the executable floor for structural documentation quality, complementing the manual cross-document validation recorded in `CROSS_DOCUMENT_VALIDATION.md`.

## Validation Checks

| Check | Failure Condition |
|-------|-------------------|
| Non-empty content | Any `.md` file in the documentation tree that is empty or effectively blank fails validation |
| Expected structure present | Missing pillar directories or expected file inventory entries fail validation |
| Tree consistency | Deviations from the 12-pillar structure (including the merged registers/audit sections inside pillar 12) fail validation |

Run it with:

```bash
python3 docs/HUNTIQ_SYSTEM_DOCUMENTATION/12_QUALITY_TESTING_AND_DOCUMENTATION_GOVERNANCE/11_DOCUMENTATION_VALIDATION/validate_docs.py
```

## Standing in the Pipeline

| Aspect | Status |
|--------|--------|
| Runnable locally on demand | ✅ |
| Wired into CI alongside the frontend build workflow | ❌ not configured |
| Content-level semantic checks (source citation presence, claim verification) | ❌ manual discipline per `08_DOCUMENTATION_STANDARDS.md` |

## Recommended Extension Path

1. Add a CI step executing the validator on every push touching `docs/`.
2. Extend checks to assert every `.md` begins with a `# Title` heading and contains a `**Source:**` line, enforcing the documentation standards mechanically.
3. Optionally assert registry files remain non-empty and that pillar `00_DOMAIN_INDEX.md` files exist for all twelve pillars.
