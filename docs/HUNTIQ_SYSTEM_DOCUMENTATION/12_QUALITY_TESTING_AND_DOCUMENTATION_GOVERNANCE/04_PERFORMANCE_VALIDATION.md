# Performance Validation

**Source:** index migrations (040/047/057), pool and limiter configuration, AI timing fields in `backend/internal/ai/types.go`

## Nature of This Record

No load tests or benchmark suites exist (see concurrency/load testing doc). Performance validation in this repository is therefore **design-derived**: it documents the mechanisms that bound latency and throughput, plus the per-request timing fields that make real measurements possible once collected.

## Latency-Bounding Mechanisms

| Mechanism | Effect |
|-----------|--------|
| Partial/composite indexes on approved listings; trigram and full-text search indexes (migrations 040/047) | Hot catalog queries avoid scanning non-active rows; fuzzy/similarity searches served by GIN indexes |
| Query-understanding PL/pgSQL functions (migration 039) | Query normalization pushed server-side, avoiding repeated round-trip preprocessing |
| pgxpool warm pool (min 5) + binary protocol | Avoids connection handshake cost on hot paths |
| Local (zero-Gemini) classification | Out-of-domain/social requests complete without external API latency |
| Listing context cap of 6 cards and 4-turn history | Bounds AI prompt size and Gemini latency/token cost |
| Rate limiters per family | Converts client pressure into bounded request rates per key |

## Available Measurement Signals

| Signal | Where Produced |
|--------|----------------|
| `latency_ms` per AI request (end-to-end pipeline) | Computed in `AIService.ProcessQuestion`, returned in every chat response |
| `tokens_used` per AI request | Populated from Gemini metadata, returned per response |
| Gemini/model identity and fallback occurrences | `fallback_used` flag per response |
| Rate-limit rejections | 429 responses (not aggregated today) |

## Validation Plan for Real Numbers

1. Collect `latency_ms`/`tokens_used` server-side into a log/metrics sink and report p50/p95 per intent path.
2. Run the load plan defined in the concurrency document; record first saturation points for catalog browse/search, category tree reads, and AI chat.
3. Compare measured results against configuration-derived ceilings (pool 25, limiter families, AI 25s timeout) and update this document and the capacity-planning doc with measured values, clearly dated.

Until measured data exists, any performance figure outside this document must be treated as an estimate, not a validated claim.
