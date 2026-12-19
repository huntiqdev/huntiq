# Parameter Sources and Resolution

**Pillar:** 12 — Quality, Testing and Documentation Governance  
**Status:** PARTIALLY_DOCUMENTED — there is no single global precedence chain; each subsystem resolves its own inputs.  
**Sources:** `backend/internal/config/config.go`, `backend/cmd/api/`, `backend/internal/repository/settings_cache.go`, `backend/ai/`, migration and seed loaders

## Separate Configuration Surfaces

| Surface | Typical load/change behavior | Important limit |
|---|---|---|
| Process environment | Read during application startup or by an explicit runtime consumer | Defaults and validation vary by setting; a parsed variable may not be wired to the behavior users expect. |
| Database platform settings | Read by setting-aware handlers/services, sometimes through a cache | Not every setting is read dynamically or affects every process. |
| AI policy and seed files | Loaded by a specific process/seed path | File values only affect behavior if the consuming code reads and enforces them. |
| Code constants | Compiled into a binary | Changes require a rebuild/redeploy. |
| Migration-defined types/constraints | Applied through database migrations | Enforce only in databases where those migrations have run. |

These surfaces are not a universal priority list. A business value, security secret, runtime limit, and schema constraint have different consumers and may not override one another.

## Known Wiring Examples

- `MAX_UPLOAD_MB` is parsed in configuration, while `main.go` constructs the upload handler with a 20 MB constant.
- `REDIS_ADDR` selects Redis or in-memory cache; the route limiters use their own process-local storage.
- The Python AI process receives a runtime model argument from Go configuration; the policy file has no model field.
- Migration files describe intended schema state, not proof of deployment application.

Before documenting a setting as effective or administrator-tunable, trace its reader to the behavior and verify reload/restart semantics.
