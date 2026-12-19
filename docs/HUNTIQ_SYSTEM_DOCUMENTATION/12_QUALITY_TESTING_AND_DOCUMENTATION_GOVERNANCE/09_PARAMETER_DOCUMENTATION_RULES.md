# Parameter Documentation Rules

**Pillar:** 12 — Quality, Testing and Documentation Governance  
**Status:** GOVERNANCE_GUIDANCE — register coverage is a review task, not automatically enforced by code.  
**Sources:** `backend/internal/config/config.go`, `backend/cmd/api/routes.go`, `backend/ai/policy.json`, migrations, frontend manifests

## Parameter Surfaces

| Surface | Examples | Evidence source |
|---|---|---|
| Environment variables | Database, app, AI, payment, identity, cache, and upload settings | Config readers and process startup. |
| Database-managed settings | Maintenance/payment modes and public settings | Settings repositories and migrations. |
| Policy/seed files | AI policy declarations, taxonomy and location data | Loader code and checked-in files. |
| Code-defined behavior | Rate limits, timeouts, request caps and fallback rules | Constructors and call sites. |
| Database constraints | Types, keys, checks and defaults | Ordered migration chain. |
| Frontend/build settings | npm scripts, backend URL resolution, rewrites | package manifests and Next configuration. |

## Recording a Parameter

For each reviewed parameter, record the exact source name, default or absence behavior, consumer, effect, environment, and evidence boundary. Distinguish parsed values from values actually passed to the subsystem. If sources disagree, cite both and trace which value reaches runtime; do not assume configuration files are authoritative merely because they contain a value.

Examples from this audit: `MAX_UPLOAD_MB` is parsed but the upload handler receives a hardcoded 20 MB limit; `REDIS_ADDR` configures the cache abstraction, not the Fiber rate limiters; the AI policy file does not define the runtime Gemini model. These are wiring/evidence gaps, not settings precedence.

## Change Records

Update the relevant register when a code change changes a parameter's name, default, consumer, or effect. Record an introducing commit only when it has been verified. Do not claim exhaustive coverage or exact parameter totals until the source surfaces and registers have been reproducibly compared.
