# Programming Languages

**Source:** `backend/go.mod`, `backend/ai/script.py`, `frontend/package.json`, `backend/internal/database/migrations/`

## Language Register

| Language | Runtime/Version | Where Used | Share |
|----------|----------------|-----------|-------|
| Go | 1.26 (`go 1.26.0` in go.mod) | Entire backend API: handlers, services, repositories, middleware, CLI tools (`cmd/api`, `cmd/seed`, `cmd/admin-recovery`) | Majority of application code |
| TypeScript | 5.7.2 | Frontend: all pages, components, libs under `frontend/src/` | Second largest body of code |
| SQL (PostgreSQL dialect) | PostgreSQL 16-class feature set (ENUMs, ltree, trigram, PL/pgSQL) | 65 migration files + handwritten repository queries | Schema and data access |
| Python | 3 (stdlib only) | `backend/ai/script.py` — AI engine: classification, language detection, Gemini transport, localized responses | Single-file engine |
| CSS (Tailwind utility classes) | Tailwind 3.4.19 | Styling across frontend components | Declarative styling |
| YAML | GitHub Actions syntax | `.github/workflows/webpack.yml` | CI only |
| Dockerfile syntax | `backend/Dockerfile` | Container build | Build only |
| Markdown | This documentation set | `docs/HUNTIQ_SYSTEM_DOCUMENTATION/` | Documentation |

## Language Boundary Rules

- Go never embeds Python; it launches `script.py` as a subprocess over loopback HTTP only.
- Python never imports third-party packages; the AI engine is deliberately stdlib-only to eliminate PyPI supply-chain exposure.
- SQL lives in repositories (queries) and migration files (DDL); handlers never concatenate SQL.
- TypeScript never embeds SQL or secrets; all data access flows through the Go API.
