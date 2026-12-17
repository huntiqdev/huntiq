# Pillar 11 — Infrastructure and Operations: Domain Index

**Source:** `backend/Dockerfile`, `backend/Makefile`, `backend/.air.toml`, `.github/workflows/webpack.yml`, `backend/internal/config/config.go`

## Overview

HUNTIQ runs as two long-lived application processes (Go API, Next.js frontend) backed by PostgreSQL, optional Redis, and a supervised Python AI subprocess. TLS terminates at a reverse proxy/CDN in front of both applications.

## Documents in This Pillar

| File | Description |
|------|-------------|
| `01_INFRASTRUCTURE_OVERVIEW.md` | Physical/logical topology of all runtime components |
| `02_ENVIRONMENT_ARCHITECTURE.md` | Development vs production environment separation |
| `03_LOCAL_DEVELOPMENT_ENVIRONMENT.md` | Dev loop: Air, dev scripts, seed/admin CLIs |
| `04_DEPLOYMENT_ARCHITECTURE/` | Build/release, workflows, environment config, rollback |
| `05_NETWORK_AND_CONNECTIVITY.md` | Ports, proxies, DNS, geo-block |
| `06_SERVER_AND_RESOURCE_MANAGEMENT.md` | Process supervision and resource budgets |
| `07_CACHING_AND_STORAGE.md` | Redis cache and upload storage |
| `08_MONITORING_AND_OBSERVABILITY/` | Health checks, logging, metrics, alerting, tracing |
| `09_BACKUP_AND_DISASTER_RECOVERY.md` | Backup and DR posture |
| `10_SCALABILITY_AND_CAPACITY_PLANNING.md` | Scaling limits and growth path |
| `11_OPERATIONAL_RUNBOOKS.md` | Procedure index for common operations |

## Honest Posture

Implemented and verified infrastructure: local development workflow, migration runner, seed/admin CLIs, Docker build spec, health endpoint for AI, config fail-secure startup, loopback-isolated AI subprocess, and rate-limited single-process API.

Not implemented (documented as gaps, not as features): metrics/tracing/alerting pipelines, automated backup/restore, automated rollback, autoscaling, and orchestration manifests.
