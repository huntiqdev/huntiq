# Build and Release

**Source:** `backend/Dockerfile`, `backend/Makefile`, `frontend/package.json`, `.github/workflows/webpack.yml`

## Build Artifacts

| Artifact | Built By | Output |
|----------|----------|--------|
| Go API binary | `go build` / Makefile target | `backend/build/` executable |
| Backend container image | `backend/Dockerfile` | Container image including the Go binary plus `backend/ai/script.py` and `backend/ai/policy.json` (required at runtime by the supervisor's path resolution) |
| Frontend production bundle | `npm run build` (Next.js/webpack) | `.next/` build consumed by `npm run start` |

## Build Verification Performed

During the repository cleanup sprints the following checks were verified passing:

- `go build` of the backend after migration consolidation and test removal
- `tsc --noEmit` (`npm run typecheck`) for the frontend
- CI webpack workflow exercises the frontend build path

## Release Definition

A release is a git commit on the working branch (`feat/ai-final-master-architecture`) from which both application artifacts are built. There is no separate release branch model, tag-based pipeline, or artifact registry configured in the repository.

## Release Contents Checklist

1. Go binary/image containing compiled API + AI engine files.
2. Frontend `.next` build deployed behind the reverse proxy.
3. Environment variable set for the target tier (see `ENVIRONMENT_CONFIGURATION.md`).
4. Database schema state confirmed equal to the repository's 65-migration set (`schema_migrations` rows).
5. Seed/bootstrap state present (platform settings, admin accounts) where the tier requires it.

## CI

`.github/workflows/webpack.yml` builds the frontend bundle on push. It does not build the Go image, publish artifacts, or deploy — backend image builds happen locally or on the deployment platform.
