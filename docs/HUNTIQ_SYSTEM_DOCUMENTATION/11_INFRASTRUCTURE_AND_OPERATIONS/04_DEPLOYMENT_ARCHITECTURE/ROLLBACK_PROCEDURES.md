# Rollback Procedures

**Source:** `backend/internal/database/migrate.go`, git history, deployment model

## Application Rollback (Implemented Path)

Rolling back application code is a redeploy of a prior commit:

1. Identify the last-known-good commit on the branch (recorded milestones exist in git history).
2. Rebuild both artifacts from that commit (Go binary/image; frontend `.next` build).
3. Restart processes with the existing environment variable set (unchanged secrets are valid across versions).
4. Verify `/api/ai/health` and a public catalog endpoint.

Because environment variables and `platform_settings` are version-independent, application rollback requires no configuration rollback.

## Schema Rollback Considerations

The migration system is **forward-only by design**:

- Migrations apply only versions missing from `schema_migrations`.
- No down-migration files exist; there is no automated schema reversal.
- Historical restructuring sprints (taxonomy consolidation, migration renumbering 79→65) explicitly pre-recorded all versions as applied rather than reverting data.

Therefore a schema-incompatible release must be rolled back by:

1. Restoring the database from backup taken before the release (platform-managed restore), or
2. Pointing the application at a pre-migration database copy while the forward release is repaired.

Both paths depend on platform backup tooling; the application provides no rollback primitives.

## Data-Level Rollbacks

| Change Type | Rollback Mechanism |
|-------------|--------------------|
| `platform_settings` updates | Re-set via admin settings API; every change is recorded in `settings_change_log` (including reasons where supplied) |
| Admin enforcement actions | `account_appeals` workflow and `admin_logs` provide the record needed to reverse a ban/warning |
| Listing moderation decisions | Re-review via the admin product endpoints (`status` transitions are reversible through review actions) |
| Financial data | `financial_audit_logs` record assumption/scenario changes; corrections are made by new entries, not edits |

## Gap Register

| Rollback Capability | Status |
|---------------------|--------|
| Automated image-level rollback | ❌ |
| Down migrations | ❌ by design |
| Backup-restore rehearsal | ❌ not performed |
| Traffic-switch rollback (proxy re-point) | ⚠️ Possible manually via reverse proxy config |
