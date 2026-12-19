# Pillar 11 — Infrastructure and Operations

**Pillar:** 11 — Infrastructure and Operations  
**Status:** PARTIALLY_DOCUMENTED — repository configuration is described; production topology, runtime composition, and operational controls remain unverified.  
**Sources:** `backend/Dockerfile`, `backend/Makefile`, `backend/.air.toml`, `.github/workflows/webpack.yml`, `backend/internal/config/config.go`

## Scope

This pillar describes development and deployment configuration, network/cache/storage boundaries, process and resource management, monitoring, backups, capacity, and operational procedures. Its pages distinguish checked-in source from live deployment evidence.

| Topic | Primary page |
|---|---|
| Infrastructure/environment model | `01_INFRASTRUCTURE_OVERVIEW.md`, `02_ENVIRONMENT_ARCHITECTURE.md` |
| Local development and deployment | `03_LOCAL_DEVELOPMENT_ENVIRONMENT.md`, `04_DEPLOYMENT_ARCHITECTURE/` |
| Network, resources, cache and storage | `05_NETWORK_AND_CONNECTIVITY.md`–`07_CACHING_AND_STORAGE.md` |
| Monitoring and recovery | `08_MONITORING_AND_OBSERVABILITY/`, `09_BACKUP_AND_DISASTER_RECOVERY.md` |
| Capacity and operational procedures | `10_SCALABILITY_AND_CAPACITY_PLANNING.md`, `11_OPERATIONAL_RUNBOOKS.md` |

## Current Evidence Boundary

The repository contains a Go API Docker build, a Next.js frontend, PostgreSQL migrations, optional Redis caching, and code that attempts to launch a Python AI subprocess. The checked-in final backend image omits Python and AI assets, so the AI process is not available from that image as written. API `/health` is static; AI health is a separate dependency probe. CI defines lint/typecheck/build, migration validation, Go tests, and API build steps.

TLS termination, reverse proxies, deployed process count, Redis use, backup/restore, external alarms, production migration state, and live provider access are deployment facts and remain unverified without environment evidence. Do not infer them from the presence of config fields or deployment templates.
