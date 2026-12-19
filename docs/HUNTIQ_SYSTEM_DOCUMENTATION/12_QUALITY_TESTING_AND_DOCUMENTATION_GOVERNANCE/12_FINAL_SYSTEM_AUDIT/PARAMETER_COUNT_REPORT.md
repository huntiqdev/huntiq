# Parameter Count Report

**Pillar:** 12 — Quality, Testing and Documentation Governance  
**Status:** IN_PROGRESS — only directly countable source subsets are recorded; no exhaustive source-to-register count has been verified.  
**Review date:** 2026-12-19

## Verified Source Counts

| Surface | Count/result | Evidence and limit |
|---|---:|---|
| Fiber route limiter instances | 8 | `backend/cmd/api/routes.go`: public, search, auth, OTP, referral, contact, upload, AI. Does not count gateway/proxy limits. |
| Frontend npm scripts | 6 | `frontend/package.json`; the `test` script has no matching frontend test files in the current tree. |
| Latest checked-in migration number | 078 | Highest numbered migration reviewed; not a count of applied production migrations. |

## Counts Not Certified

No reproducible exhaustive count is recorded for environment variables, database settings, AI policy leaves, schema value domains, runtime constants, or all frontend/build parameters. Existing register entries and historical totals require row-by-row reconciliation with current readers and call sites. In particular, `MAX_UPLOAD_MB` is parsed but not wired into the upload handler, and Gemini model selection is not a parameter in `policy.json`.

Do not use previous aggregate totals or “one-to-one coverage” statements as current evidence until a script or documented manual method produces the same result from source and registers.
