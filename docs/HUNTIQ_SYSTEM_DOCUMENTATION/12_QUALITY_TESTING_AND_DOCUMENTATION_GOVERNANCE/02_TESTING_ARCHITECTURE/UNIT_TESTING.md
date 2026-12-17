# Unit Testing

**Source:** repository state at documentation time; deletion history of test suites

## Historical State (Removed)

The repository previously contained unit-level tests alongside the code they exercised — examples visible in the file tree before cleanup included `backend/internal/ai/service_test.go` and `backend/internal/database/migrate_test.go`. The master cleanup sprint deleted all 25 Go test files, 10 Python tests, and 2 frontend test files.

## Current State

No unit test suites exist in the repository. Verification of unit-level behavior is performed through:

- Compile-time guarantees (Go static typing across handler/service/repository layers; TypeScript `tsc --noEmit`).
- Startup assertions in `config.Load()` acting as executable tests of deployment configuration.
- Browser-level manual smoke checks recorded per bug fix during sprints.

## What Unit Coverage Should Look Like When Restored

Highest-value first targets, chosen for determinism and low fixture cost:

| Target | Tests Worth Writing |
|---------|--------------------|
| `internal/config` | Secret length/base64/URL validation fatals; `NewTestConfig` isolation; `IsAllowedOrigin` matrix incl. dev loopback rules |
| `internal/ai` | `isFastDeterministicIntent` table; `formatBrowseLabel` per language/locale; browse URL parameter assembly |
| AI engine (`script.py`) | Language detection matrix (Ge'ez ti vs am scoring; Latin Amharic/Tigrinya/Oromo markers); jailbreak/privacy/pure-math regex hits and marketplace-math exceptions |
| Repositories (with a scratch DB) | Parameter binding for product filters (`search/min/max/type/condition`) |
| Frontend utilities | Taxonomy helpers and language label maps |

Constraints to respect when restoring: Go tests must not require live Gemini or Telebirr (inject stubs at the supervisor boundary); Python tests must keep the stdlib-only engine dependency-free; frontend tests should reuse the existing `node --test` script hook already present in `package.json`.
