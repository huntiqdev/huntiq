# Rollback Procedures

**Pillar:** 11 — Infrastructure and Operations  
**Status:** PARTIALLY_IMPLEMENTED — source migrations are forward-only; production rollback and backup restore are unverified.  
**Sources:** `backend/internal/database/migrate.go`, migration directory, deployment artifacts

## Application rollback

The repository contains no automated deployment rollback workflow. Rebuilding a prior source revision is possible, but the matching artifacts, environment variables, frontend/backend compatibility, and traffic switch depend on the deployment platform and were not verified.

## Schema rollback

The migration runner applies forward migrations and no corresponding down-migration mechanism was found. A code rollback after an incompatible schema change may require a compatible forward fix or a provider-managed database restore. Backup availability and restore readiness are unverified.

The prior statement that a live database had a specific migration count was a historical snapshot, not current production evidence. Compare the target `schema_migrations` state to the checked-in migration sequence before any rollback or redeploy.

## Operational limits

No backup restore rehearsal, blue/green switch, automated rollback trigger, or release artifact registry was found in checked-in deployment configuration. Use the platform's approved recovery process and verify data impact before restoring production state.
