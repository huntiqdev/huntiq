# Integration Testing

**Source:** deletion history (`backend/cmd/api/master_e2e_test.go` removed), route architecture in `backend/cmd/api/routes.go`

## Removed Integration Coverage

The backend previously carried a master integration suite (`cmd/api/master_e2e_test.go`) exercising the assembled route table end-to-end. It, along with every other Go test file, was removed in the master cleanup sprint. No replacement integration suite exists.

## Integration Surfaces That Need Coverage

| Boundary | What an Integration Test Must Prove |
|----------|-------------------------------------|
| Router + middleware | Global chain order (OptionalAuth → maintenance → geo-block → CSRF) and per-family gates (role, permission, tier) return 401/403/403-tier correctly |
| Handler ↔ service ↔ repository ↔ PostgreSQL | Parameterized queries bind filters correctly and map `pgx.ErrNoRows` to 404 |
| Go ↔ Python AI engine | Supervisor contract: classify rejection path yields zero-token responses; chat path returns listings/browse URL; health probe honors internal token |
| Payments | Webhook/state-machine transitions; demo simulation confined to demo mode; absent Telebirr credentials fail closed |
| Migrations | Fresh database reaches the recorded 65-version state; already-recorded versions never re-run |

## Practical Restore Plan

1. Stand up an ephemeral PostgreSQL instance per run (schema applied by `migrate.go`).
2. Boot the Go app with `NewTestConfig()`-style ephemeral secrets and the AI engine allowed to fail health (AI routes asserted for graceful fallback rather than live Gemini calls).
3. Drive requests with Fiber's in-process app handle — no network listener required — asserting status codes and JSON envelopes documented in `04_API_ARCHITECTURE/API_ERROR_CONTRACTS.md`.
4. Keep the suite as the single `master` integration entry point so CI cost stays bounded.

Until such a suite is restored, integration correctness is backed only by the manual smoke procedures and route-table reviews recorded in `01_QUALITY_ASSURANCE_STRATEGY.md`.
