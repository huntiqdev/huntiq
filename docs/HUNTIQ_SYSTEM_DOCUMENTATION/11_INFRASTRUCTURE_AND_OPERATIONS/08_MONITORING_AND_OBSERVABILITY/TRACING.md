# Tracing

**Source:** `backend/cmd/api/main.go`, `backend/internal/ai/python_process.go`, request flow analysis

## Current State

Distributed tracing is **not implemented**. No OpenTelemetry, Jaeger, Zipkin, or equivalent instrumentation exists in either dependency manifest, and no trace context propagation occurs between layers.

## Request Lifecycle as Manually Traceable Today

Although no trace IDs exist, the request path is deterministic and short enough to reason about end-to-end:

1. Browser → Next.js rewrite proxy → Go Fiber route with global middleware chain (OptionalAuth → maintenance → geo-block → CSRF).
2. Route-level middleware (limiter and/or auth gates).
3. Handler → service → repository (single process, single goroutine).
4. Optional AI branch: `AIService` → loopback HTTP to the Python engine → Gemini HTTPS call and back.
5. Response serialization back through the same call chain.

Failure diagnosis therefore relies on correlating client-visible symptoms (status codes, `latency_ms`, `fallback_used`, `tokens_used` on AI responses) with the plain-text log events documented in `APPLICATION_LOGGING.md`.

## Correlation Gaps

| Gap | Diagnostic Impact |
|-----|-------------------|
| No request IDs | Cannot tie a user-reported failure to specific log lines |
| No span timings per layer | Cannot attribute AI latency between classify, DB search, and Gemini |
| No cross-process trace context (Go → Python) | Engine-side events cannot be joined to the originating request |

## Instrumentation Path (Future Work)

Adding tracing is additive: a Fiber middleware creating/receiving W3C `traceparent`, wrapping repository calls and the two AI HTTP hops as spans, and emitting the same to a collector. The Python engine could echo the trace header into its `[HUNTIQ-AI]` log lines to close the cross-process gap without adding dependencies on its stdlib-only constraint.
