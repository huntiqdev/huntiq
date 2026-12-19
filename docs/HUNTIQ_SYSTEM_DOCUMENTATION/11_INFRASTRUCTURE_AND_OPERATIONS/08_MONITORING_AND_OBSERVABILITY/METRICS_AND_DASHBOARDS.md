# Metrics and Dashboards

**Pillar:** 11 — Infrastructure and Operations  
**Status:** PARTIALLY_IMPLEMENTED — business analytics and per-response AI diagnostics exist; no exported operational metrics pipeline was found.  
**Sources:** `backend/internal/ai/types.go`, `backend/internal/ai/service.go`, admin analytics handlers/repositories, `backend/cmd/api/routes.go`

## Available Data

AI responses can include latency, token-use, model/fallback diagnostics. The reviewed code does not establish a durable time-series store for those values. Admin analytics endpoints return business aggregates computed from application data; they are not service telemetry such as request-rate, latency distributions, or error-rate counters.

The repository exposes health and operations views, but no Prometheus `/metrics` endpoint, metrics exporter, or checked-in Grafana/dashboard definition was found. Production monitoring may be configured externally and remains unverified.

## Measurement Boundary

Response diagnostics describe an individual AI call and can be absent or reflect fallback behavior. They do not provide fleet-wide percentiles, historical trends, or capacity measurements. Rate-limit responses likewise do not establish an aggregated rejection metric.

## Evidence Needed for Capacity Claims

Record the source, time window, deployment size, workload, and measurement method for any operational dashboard or performance claim. Useful future signals include request counts and durations by route family, error rates, database-pool usage, worker failures, AI latency/fallbacks, and media storage capacity. No SLO or measured capacity is asserted here.
