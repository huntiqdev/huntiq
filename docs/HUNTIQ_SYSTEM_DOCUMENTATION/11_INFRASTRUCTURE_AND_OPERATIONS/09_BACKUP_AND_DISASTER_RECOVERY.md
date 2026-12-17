# Backup and Disaster Recovery

**Source:** `backend/internal/database/migrations/`, `backend/internal/database/loccatdata/`, deployment model

## Backup Inventory

| Asset | Backup Mechanism | Status |
|-------|------------------|--------|
| PostgreSQL data | Platform-level backup (pg_dump/WAL) | ❌ Application provides none; depends on hosting platform |
| Uploaded files (`UPLOAD_DIR`) | None in application code | ❌ Requires separate file-level backup |
| Environment/secret set | Deployment platform secret store | ❌ Not mirrored in-repo (correctly — but means loss of platform config loses secrets) |
| Schema definition | 65 migration files in git | ✅ Fully recoverable from source control |
| Category/location taxonomy data | Seed data under `internal/database/loccatdata/` | ✅ Recoverable via re-seed |
| AI policy | `backend/ai/policy.json` in git | ✅ Recoverable |
| AI chat transcripts | Not stored by policy | N/A — nothing to back up |

## Schema-Only Recovery Path (Implemented)

If data is lost but code survives, the schema can be rebuilt deterministically: starting the Go process applies any unrecorded migration versions in order, and `cmd/seed` restores taxonomy/location/settings/admin bootstrap rows from the committed seed data. This restores a functional, empty marketplace — not transactional history.

## Disaster Recovery Targets (Design Baseline)

| Metric | Target (recommended) |
|--------|---------------------|
| RPO (max acceptable data loss) | 24 hours |
| RTO (restoration time) | 4 hours |
| Backup verification cadence | Monthly restore test |

## DR Procedure Outline (Manual Today)

1. Provision replacement host/containers for Go API, Next.js, PostgreSQL (+ Redis if used).
2. Restore the latest database backup into the new PostgreSQL instance.
3. Re-apply environment variables for the tier.
4. Start the Go process; confirm `schema_migrations` matches the release's migration set (no unapplied versions beyond the release head).
5. Restore uploads directory contents to the same `UPLOAD_DIR` path.
6. Repoint DNS/proxy at the new frontend/API hosts.
7. Smoke-verify `/api/ai/health`, public catalog, and an authenticated login.

## Gap Register

| Gap | Consequence |
|-----|-------------|
| No scheduled, verified backups under application control | Data loss bounded only by platform policy |
| Uploads excluded from DB backups | Product images and KYC documents can be lost while SQL data survives |
| No restore rehearsal documented | Untested procedures; RTO unverifiable |
| Forward-only migrations | Schema rollback requires backup restore (see `04_DEPLOYMENT_ARCHITECTURE/ROLLBACK_PROCEDURES.md`) |
