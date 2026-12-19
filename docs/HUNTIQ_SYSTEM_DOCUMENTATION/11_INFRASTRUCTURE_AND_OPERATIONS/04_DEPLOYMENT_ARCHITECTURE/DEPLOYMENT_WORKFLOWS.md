# Deployment Workflows

**Pillar:** 11 — Infrastructure and Operations  
**Status:** PARTIALLY_IMPLEMENTED — CI build checks exist; automated deployment and production topology are unverified.  
**Sources:** `backend/Dockerfile`, `.github/workflows/webpack.yml`, `backend/cmd/api/main.go`

## Checked-in CI

GitHub Actions validates migrations, runs Go tests and builds the API binary; it also runs frontend lint, typecheck, and build. The workflow does not publish artifacts or deploy them.

## Runtime notes

The backend Docker image contains the Go binary but not Python or the AI script/policy. API initialization logs a warning and continues if the Python AI supervisor cannot start. A deployment that requires AI must supply Python and the script/policy explicitly.

Migration application and startup behavior are defined by the current database runner and API initialization code. The repository does not establish that 65 migrations are applied to a live database or that any current production schema matches the checked-in migration head. No committed production Compose/Kubernetes deployment or post-deploy smoke suite was found.

Reverse proxy routing, environment provisioning, database backup, and traffic switching are deployment-specific. Verify them in the target environment before treating a release as operational.
