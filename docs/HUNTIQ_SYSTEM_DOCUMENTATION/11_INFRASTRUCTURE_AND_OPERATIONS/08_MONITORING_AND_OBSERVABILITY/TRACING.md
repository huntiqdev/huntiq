# Tracing

**Pillar:** 11 — Infrastructure and Operations  
**Status:** NOT_IMPLEMENTED in the reviewed application source; external tracing is unverified.  
**Sources:** `backend/go.mod`, `backend/cmd/api/main.go`, `backend/cmd/api/routes.go`, `backend/internal/ai/`

## Current State

No OpenTelemetry or other tracing instrumentation, trace-context middleware, or checked-in collector configuration was found in the reviewed source. Go and Python logs therefore do not carry a shared trace identifier by default. No production tracing service was inspected.

## Request Path

A representative request can pass through the browser or Next.js server, the Fiber route and its global/route-specific middleware, then handler/service/repository code. AI requests can additionally cross from Go to the local Python HTTP service and, when configured and reachable, to Gemini. The exact path depends on route and deployment; the Python dependency is absent from the checked-in final backend container image.

Without trace context, latency and failures cannot be attributed consistently across those boundaries. AI response diagnostics are per-response fields and do not substitute for distributed spans.

## Evidence Needed

Any future tracing claim should identify instrumentation and propagators, sampled spans, redaction rules, collector/exporter, retention, and a verified end-to-end trace across the deployed components.
