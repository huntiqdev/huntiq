# Version and Compatibility Matrix

**Source:** `backend/go.mod`, `frontend/package.json`, `backend/internal/config/config.go`, `backend/ai/policy.json`

## Platform Version Matrix

| Component | Pinned Version | Compatibility Notes |
|-----------|---------------|---------------------|
| Go toolchain | 1.26.0 (`go 1.26.0`) | Module requires Go ≥ 1.26 semantics |
| Fiber | v2.52.16 | Fiber v2 API surface; middleware (`limiter`) used from v2 line |
| pgx | v5.12.0 | PostgreSQL wire protocol v3; works with PostgreSQL 12+ |
| JWT library | v5.3.1 | v5 API (`jwt/v5` import path) |
| WebAuthn | v0.18.2 | W3C WebAuthn Level 2; requires `fxamacker/cbor/v2` v2.9.4 |
| go-redis | v9.23.0 | Redis server 6.2+ recommended |
| Node/npm runtime | Node ≥ 18-class (Next.js 16 requirement) | Dev/prod servers bind `127.0.0.1` |
| Next.js | ^16.4.6 | App Router; rewrites proxy to Go on port 8080 |
| React | ^19.3.1 | React 19 line |
| TypeScript | ^5.7.2 | `tsc --noEmit` passes |
| Tailwind CSS | ^3.4.19 | v3 config format (`tailwind.config.ts`) — not v4 syntax |
| PostgreSQL server | 12+ (feature-dependent) | Uses pg_trgm, ltree, uuid-ossp, unaccent, btree_gist extensions; ENUMs and recursive CTEs |

## Configuration Value Matrix

| Config | Where Defined | Value |
|--------|--------------|-------|
| Gemini model default | `config.go` | `gemini-3.5-flash` |
| Gemini model documented | `policy.json` | `gemini-1.5-flash` |
| AI policy version | `policy.json` | `2.0` |
| Supported AI languages | `policy.json` | `en`, `am`, `ti`, `or` (`om` normalized to `or`) |
| AI max history turns | `policy.json` | 4 |
| Python HTTP client timeout | `python_process.go` | 25s per request |
| Python startup budget | `python_process.go` | 10s (health probe 3s) |
| App port | `config.go` | 8080 default |
| DB pool | `config.go` | max 25 / min 5 |
| Upload limit | `config.go` | 20 MB per file (`MAX_UPLOAD_MB`) |
| ULTRA CNAME base | `config.go` | `domains.huntiq.et` default |
| NIDP timeout | `config.go` | 15s default |

## Known Drift Items

| Item | Drift | Resolution Rule |
|------|-------|-----------------|
| Gemini model name | `config.go` default (`gemini-3.5-flash`) vs `policy.json` (`gemini-1.5-flash`) | Runtime value is whatever `GEMINI_MODEL` env sets; both documented defaults are recorded here as the drift register entry |
| Upload limiter (20/hour) vs `MAX_UPLOAD_MB` (20 MB) | Coincidental equal numbers, unrelated limits | Distinct dimensions: request count vs. per-file size |

## Frontend↔Backend Contract Compatibility

- Frontend calls `/api/*`; Next.js rewrite proxies to the Go server — backend port changes require only the rewrite target update.
- Response fields are additive-only across releases (see `API_VERSIONING.md`), keeping older frontend builds functional against newer backends.
