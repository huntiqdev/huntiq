# Metrics and Dashboards

**Source:** `backend/cmd/api/routes.go`, `backend/internal/ai/types.go`, admin analytics endpoints

## Implemented Metrics Sources

The only numeric operational signals produced today are:

| Signal | Source | Consumer |
|--------|--------|----------|
| AI latency per request | `ChatResponse.latency_ms` computed in `AIService.ProcessQuestion` | Returned to the frontend in the response body |
| AI token usage per request | `ChatResponse.tokens_used` populated from Gemini response metadata | Returned to the frontend |
| Rate-limit rejections | Limiter middleware responses | Client-visible only; not counted anywhere |
| Business analytics (listing counts, heatmap, monthly/gantt views, fee revenue, profit by tier/period) | Admin analytics and FPA endpoints backed by SQL aggregations | Admin console pages |

These are API-visible values, not an exported metrics series.

## Metrics Pipeline Status

| Capability | Status |
|-----------|--------|
| Prometheus `/metrics` endpoint | ❌ Not implemented |
| Counter/histogram instrumentation | ❌ Not implemented |
| Time-series storage | ❌ Not implemented |
| Grafana/other dashboards | ❌ Not implemented |
| Admin-facing operational dashboards | ⚠️ Partial — business analytics pages exist (`/admin/analytics`, profit pages), including a known defect: `/admin/dashboard` renders placeholder data for non-analytics roles |

## Recommended Metric Set (Design Only)

If instrumented, the minimal high-value series would be: request rate and error rate per route family; auth and OTP failure counts; limiter rejections per family; AI classify/chat latency histograms; Gemini fallback rate; DB pool utilization (pgxpool stats); Python engine uptime counter.

Collection would require a Prometheus middleware plus a `/metrics` listener and is fully additive to the current codebase (no behavior change), which is why it is recorded as the designated growth path rather than a current feature.
