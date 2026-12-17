# Runtime and Build Tools

**Source:** `backend/Makefile`, `backend/Dockerfile`, `backend/.air.toml`, `frontend/package.json`, `.github/workflows/webpack.yml`

## Backend Runtimes and Tools

| Tool | Purpose |
|------|---------|
| Go toolchain 1.26 | Compiles backend; `go build` validated during cleanup sprints |
| `backend/Makefile` | Build/run/dev targets for the backend |
| Air (`.air.toml`) | Live rebuild/restart during development |
| `backend/Dockerfile` | Container image build for the API server |
| `cmd/seed` | CLI to seed categories, locations, settings, admins |
| `cmd/admin-recovery` | CLI to recover admin accounts outside the web portal |
| Python 3 interpreter | Runtime for the AI subprocess (`python3`, falling back to `python` in PATH discovery) |

The Docker image must ship both the Go binary and `backend/ai/script.py` plus `backend/ai/policy.json`, which the supervisor locates by walking up to six parent directories from the working directory.

## Frontend Runtimes and Tools

| Tool | Command | Purpose |
|------|---------|---------|
| Node.js + npm | `npm run dev` | Dev server bound to `127.0.0.1` (loopback-only, per `package.json` scripts) |
| Next.js build | `npm run build` | Production build (webpack-based pipeline; also exercised in CI) |
| Next.js start | `npm run start` | Production server, also loopback-bound |
| ESLint | `npm run lint` (targets `src`) | Static checks |
| TypeScript compiler | `npm run typecheck` (`tsc --noEmit`) | Type validation; verified passing after cleanup sprints |

## CI Pipeline

`.github/workflows/webpack.yml` drives the frontend webpack build. It does not currently compile the Go backend, run tests, or run security scans.

## Version Control and Hygiene

- Git branch for this work: `feat/ai-final-master-architecture`
- Backend `.gitignore` excludes `.env`; repository `.gitignore` covers build artifacts, `__pycache__`, uploads
- `go.sum` committed for dependency integrity

## Deployment Artifacts

| Artifact | Produced By |
|----------|-------------|
| Go API binary (`backend/build/`) | `go build` / Makefile |
| Backend container image | `backend/Dockerfile` |
| Next.js production build (`.next/`) | `npm run build` |
| Database schema state | 65 sequential SQL migrations applied by `migrate.go` |
| Seed data | `internal/database/loccatdata/` (locations ET.json, category files, manifest, search config) |
