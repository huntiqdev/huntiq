# Technology Coverage Report

**Pillar:** 12 — Quality, Testing and Documentation Governance  
**Status:** PARTIALLY_AUDITED — checked-in manifests and selected runtime boundaries were reviewed; full artifact/license/deployment coverage remains outstanding.  
**Review date:** 2026-12-19

## Reviewed Source Surfaces

| Surface | Current evidence | Limit |
|---|---|---|
| Go backend | `go.mod`/`go.sum`, Dockerfile, CI workflow | No vulnerability or complete SBOM scan result recorded. |
| Frontend | `package.json`/`package-lock.json`, Next config, CI workflow | Locked source dependencies do not prove the production build artifact contents. |
| Python AI | Standard-library script and Go subprocess launcher | Runtime and script are absent from the checked-in final backend image. |
| PostgreSQL | Migration files through 078 and pgx repositories | Server version, extensions, applied state, and live schema unverified. |
| Redis and external providers | Cache and adapter source/configuration | Production use, credentials, connectivity, service terms, and delivery/settlement unverified. |
| Build/operations | Makefile, Air config, Dockerfile, GitHub Actions workflow | No production topology or deployment workflow was verified. |

This is not a completeness certification. Transitive licenses, operating-system packages, runtime versions, deployment-provided services, external service terms, and vulnerability status require release-artifact and environment evidence. Absence of a dependency from one manifest does not prove absence from every deployed artifact.
