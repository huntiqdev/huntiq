# Deployment Workflows

**Source:** `backend/Dockerfile`, `.github/workflows/webpack.yml`, `backend/cmd/api/main.go`

## Implemented Workflow: Manual/Platform Deployment

The repository's concrete deployment mechanism is platform-driven (Docker image or platform build) with database migrations executed by the application itself:

1. Build the backend image from `backend/Dockerfile` (or run the binary directly).
2. Provision environment variables for the tier.
3. Start the Go process — startup sequence runs migrations before serving traffic, then boots the Python AI engine and probes its health endpoint.
4. Deploy the frontend build behind the reverse proxy with `/api/*` routed to the Go port (8080) and everything else to the Next.js server.
5. Post-deploy verification: `GET /api/ai/health`, a public catalog request (e.g., `/api/products`), and an authenticated login smoke check.

## Implemented Workflow: CI Build Check

GitHub Actions (`.github/workflows/webpack.yml`) builds the frontend webpack bundle on push, functioning as a compile gate only. It performs no deployment.

## Database Change Workflow

- Schema changes ship as new sequential migration files; the runner applies only versions absent from `schema_migrations`.
- All 65 current versions are already recorded on the live database from the consolidation sprint; new deployments start from the same recorded state.

## Not Implemented

| Workflow Step | Status |
|---------------|--------|
| Automated CD (deploy on merge/tag) | ❌ |
| Blue/green or canary rollouts | ❌ |
| Orchestration manifests (K8s, Compose) committed in-repo | ❌ |
| Automated post-deploy smoke suite | ❌ (manual checklist only) |
| Migration gating before traffic switch | ⚠️ Migrations run during startup; long migrations delay readiness rather than being gated separately |

## Rollout Ordering Rule

Start the Go API before pointing public traffic at it: migrations and the AI subprocess boot complete only after process initialization, and the reverse proxy should not route requests to an instance that has not finished its startup sequence.
