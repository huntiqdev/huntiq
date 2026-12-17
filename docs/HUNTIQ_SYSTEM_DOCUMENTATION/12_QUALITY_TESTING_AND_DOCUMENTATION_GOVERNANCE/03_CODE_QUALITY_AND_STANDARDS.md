# Code Quality and Standards

**Source:** layering observed across `backend/internal/`, frontend conventions in `frontend/src/`, git hygiene in `.gitignore` files

## Layering Standards (Backend)

The enforced architecture is strictly layered:

```
Middleware → Handler → Service → Repository → PostgreSQL
                      ↘ AI service → Python engine (loopback only)
```

| Rule | Evidence |
|------|----------|
| Handlers never contain SQL | SQL lives exclusively in repositories and migration files |
| Services never touch Fiber contexts | Services accept `context.Context`; HTTP concerns stay in handlers |
| Repositories never call services | Dependency direction is one-way downward |
| Dependencies are constructor-injected | Handler structs receive services; services receive repositories; wiring happens once in `cmd/api/main.go` |
| Requests/responses are typed structs | AI contracts fully typed in `internal/ai/types.go`; handlers parse into request structs |

## Frontend Standards

| Rule | Evidence |
|------|----------|
| TypeScript everywhere under `src/`, verified by `tsc --noEmit` | `npm run typecheck` gate |
| App Router file conventions (`page/layout/error/not-found`) | Route tree structure |
| Components grouped by domain into 13 directories | `components/` layout |
| No state library; local component state only | State management doc |
| Localization through JSON key files, no hard-coded UI copy | `src/lib/language/{en,am,ti,or}.json`; historical fixes applied precisely because keys were misplaced |
| Tailwind utility classes instead of bespoke CSS | Styling approach |
| No raw category identifiers or emoji-guessing logic in components | Replaced during taxonomy hardening sprints (constants module + DB-stored icons) |

## Data and Schema Standards

| Rule | Evidence |
|------|----------|
| Migrations forward-only, idempotent DDL, additive changes | Migration architecture doc |
| Parameterized queries only (pgx placeholders) | Injection prevention record |
| Enums/constraints as backstop for application validation | Data integrity doc |
| Secrets only via environment; `.env` git-ignored | Config governance |

## Repository Hygiene

- Scratch artifacts, `__pycache__`, tests, and redundant alias data were purged in the cleanup sprint; `.gitignore` excludes env files and build outputs; `go.sum` is committed.
- Documentation must follow `08_DOCUMENTATION_STANDARDS.md` (source-cited claims, implemented-vs-planned separation).
