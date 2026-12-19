# Concurrency and Load Testing

**Source:** concurrency design in Pillar 09; limiter configuration in `backend/cmd/api/routes.go`; supervisor state handling in `backend/internal/ai/python_process.go`

## Concurrency Correctness Mechanisms (Design-Level Evidence)

Concurrency safety in HUNTIQ rests on specific code mechanisms rather than load-test evidence:

| Mechanism | Location | Property It Provides |
|-----------|----------|---------------------|
| Atomic SQL updates (`view_count = view_count + 1`, single-use OTP flags) | repository queries | Race-free hot-path counters under concurrent requests |
| Database state machines (status enums) + unique/versioned rows | schema constraints | Prevents double-completion/double-verification in the common cases |
| RWMutex-guarded supervisor state (baseURL/token/stopped) | `python_process.go` | Safe concurrent AI calls across handler goroutines |
| pgxpool bounded connections (5–25) with context cancellation | `db.go`/`config.go` | Bounded DB saturation; canceled requests cancel queries |
| Per-IP/per-user rate limiters | `routes.go` | Converts unbounded client pressure into bounded request rates per key |

## Known Concurrency Limitations (Documented Gaps)

| Gap | Consequence Under Load |
|-----|----------------------|
| No optimistic locking on product/transaction updates | Last-write-wins for simultaneous admin/seller mutations |
| Concurrent same-user upgrades/fee verifications rely only on uniqueness constraints | Rare double-processing windows remain theoretically possible |
| In-memory limiter state | Multi-instance deployments multiply effective limits |
| Python AI engine: one process, 25s client timeout, no restart loop | Sustained AI concurrency is bounded by engine capacity and degrades to fallback replies |

## Load Testing Status

No load or performance test suite was found in the current repository. The 18 Go test files cover selected functional and database cases; they do not establish throughput, latency percentiles, or saturation points. No measured capacity result is available for any endpoint.

## Recommended Load-Test Plan (When Performed)

1. Baseline hot paths: public product browse/search, category tree reads, AI chat.
2. Enforce limiter-aware load models (requests per key within and just above thresholds) to verify 429 behavior under concurrency rather than bypassing limits with IP rotation.
3. Assert DB pool stability (no connection exhaustion below 25 concurrent in-flight queries per instance) and AI fallback-only degradation (no process failure) when the engine is saturated.
4. Record percentiles and the first saturation point per path; publish them in `04_PERFORMANCE_VALIDATION.md` to replace configuration-derived limits with measured ones.
