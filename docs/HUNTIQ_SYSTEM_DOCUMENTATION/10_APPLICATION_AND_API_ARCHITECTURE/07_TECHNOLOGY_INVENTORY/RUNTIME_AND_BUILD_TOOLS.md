# Runtime and Build Tools

**Pillar:** 10 — Application and API Architecture  
**Status:** PARTIALLY_DOCUMENTED — source build commands and CI jobs are checked in; production runtime composition is unverified.  
**Sources:** `backend/Makefile`, `backend/Dockerfile`, `backend/.air.toml`, `frontend/package.json`, `.github/workflows/webpack.yml`

## Backend

`go.mod` supplies the Go language/toolchain directive. `backend/Makefile` provides local targets; `.air.toml` configures development rebuild/restart. The repository also contains `cmd/seed` and `cmd/admin-recovery` command-line programs. The checked-in Dockerfile builds and runs the Go API binary, but its final image does not include the Python runtime, `backend/ai/script.py`, or `backend/ai/policy.json` required for the AI subprocess.

## Frontend

`frontend/package.json` defines `npm run dev`, `build`, `start`, `lint`, `typecheck`, and `test`. Dev/start bind to loopback in their scripts. CI runs `npm ci`, lint, typecheck, and build. The test script's configured frontend test files were not found in the current tree; this is not a browser test suite.

## CI Pipeline

`.github/workflows/webpack.yml` runs frontend lint/typecheck/build; backend migration validation, `go test ./...`, and an API binary build. It does not configure a dependency vulnerability scan, browser automation, load test, or deployment/release job. A checked-in workflow is not a recorded pass for a particular revision.

## Runtime Boundary

Actual deployed Go/Node/Python versions, process topology, reverse proxy, database, Redis, media persistence, and external providers must be verified from the deployment environment. The checked-in build files alone do not prove that deployment matches them.
