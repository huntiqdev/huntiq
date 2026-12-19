# Alerting

**Pillar:** 11 — Infrastructure and Operations  
**Status:** NOT_IMPLEMENTED in checked-in application configuration; deployment alerting is unverified.  
**Sources:** `backend/cmd/api/main.go`, `backend/cmd/api/routes.go`, `backend/internal/worker/`, `.github/workflows/webpack.yml`

## Current Signals

The API exposes `/health` and `/api/health`, which return a static `{"status":"ok"}` response. `/api/ai/health` probes the Python AI service. Admin routes expose system and operations health/job summaries behind permissions. These endpoints provide signals for a caller; no scheduled alert evaluator or alert delivery configuration was found in the repository.

Admin and user notification records are product features. Their presence does not establish infrastructure alerting. CI reports build/test outcomes through its configured workflow, but no production paging or alert destination is specified here.

## Evidence Boundary

No checked-in Prometheus/Alertmanager integration, external monitoring configuration, on-call destination, or alert history was found. Production platform alarms may exist outside the repository and are **UNVERIFIED**. A successful `/api/health` response only confirms that the handler responded; it does not verify PostgreSQL or provider availability.

## Operational Follow-up

If deployment alerting is configured, record its source, covered services, thresholds, delivery destinations, ownership, and a recent test event. Add database, AI dependency, worker failure, disk/media, and backup signals only where the deployment exposes measurable health and verified alert delivery.
