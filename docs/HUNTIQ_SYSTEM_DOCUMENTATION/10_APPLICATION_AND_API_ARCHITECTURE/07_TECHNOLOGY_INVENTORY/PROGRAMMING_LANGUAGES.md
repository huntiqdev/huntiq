# Programming Languages

**Pillar:** 10 — Application and API Architecture  
**Status:** IMPLEMENTED in source; deployment availability varies by artifact.  
**Sources:** `backend/go.mod`, `frontend/package.json`, `backend/ai/script.py`, `backend/internal/database/migrations/`, `.github/workflows/webpack.yml`

| Language/format | Use | Version evidence |
|---|---|---|
| Go | Fiber API, workers, CLI utilities, services and repositories | `backend/go.mod` declares `go 1.26.0`; CI selects Go using this file. The deployed toolchain was not inspected. |
| TypeScript/JavaScript | Next.js application, React components and build/lint configuration | TypeScript range is declared in `frontend/package.json`; resolved dependencies are locked in `package-lock.json`. |
| SQL (PostgreSQL) | Versioned schema/data migrations and repository queries | Migration files currently extend through 078. PostgreSQL server version and applied migration state are unverified. |
| Python | Optional local AI HTTP subprocess | Script is checked in; Python runtime version is not pinned in the backend container because the image does not include Python. |
| CSS/Tailwind | Frontend styling | Tailwind version range is declared in the frontend manifest. |
| YAML, Dockerfile, Markdown | CI workflow, container build, and project documentation | Source files define the formats; they do not establish production deployment topology. |

The API launches Python as a subprocess; the subprocess inherits the Go process environment. Most database access is implemented through Go/pgx. Review the specific code path rather than assuming a language boundary enforces secrecy, isolation, or layer separation.
