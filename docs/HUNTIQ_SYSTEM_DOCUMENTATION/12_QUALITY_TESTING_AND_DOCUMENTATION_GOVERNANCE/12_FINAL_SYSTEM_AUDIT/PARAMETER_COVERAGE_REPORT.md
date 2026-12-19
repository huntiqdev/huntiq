# Parameter Coverage Report

**Pillar:** 12 — Quality, Testing and Documentation Governance  
**Status:** IN_PROGRESS — register coverage and runtime wiring have not been exhaustively reconciled.  
**Review date:** 2026-12-19

## Current Assessment

| Parameter surface | Review state | Known boundary |
|---|---|---|
| Process environment | Partially reviewed | Config parsing does not prove all values affect runtime; `MAX_UPLOAD_MB` is parsed but not connected to the upload handler's 20 MB argument. |
| Database-managed settings | Unverified as a complete set | Readers and caches vary by setting; no live database values were queried. |
| AI policy | Partially reviewed | Some declarations are finite policy inputs; the file is not a general runtime enforcement layer and does not select the model. |
| Route limits | Source values reviewed | Eight route-local limiter instances; they are process-local and are not distributed through Redis. |
| Timeouts/resource limits | Partially reviewed | Values exist in config/code; full source-to-consumer coverage is outstanding. |
| Schema values/constraints | Migration files reviewed through 078 | Intended migration state only; deployed schema was not inspected. |
| Frontend/build settings | Package/config sources reviewed | Deployment-specific backend URL/proxy behavior remains unverified. |

## Remaining Reconciliation

Compare every setting/register row with its reader, consumer, default, environment, and reload behavior. Include environment reads outside central config, code literals, policy/file loaders, database settings, migration constraints, and frontend/server build configuration. A complete-coverage verdict is withheld until this comparison is reproducible and missing or unwired values are resolved or explicitly recorded.
