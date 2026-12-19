# Backup and Disaster Recovery

**Pillar:** 11 — Infrastructure and Operations  
**Status:** UNVERIFIED — production backup and recovery configuration is not present in the checked-in application deployment artifacts.  
**Sources:** `backend/Dockerfile`, `backend/internal/database/migrate.go`, `backend/internal/database/loccatdata/`, `backend/internal/handler/upload_handler.go`

## Backup boundary

No in-application PostgreSQL backup or restore job was found. The checked-in backend image creates a local uploads directory but does not define a persistent volume or file backup. Database backup, uploaded-image durability, secret backup, encryption, retention, and restore testing depend on deployment configuration and were not verified.

Schema migrations and taxonomy/location seed files are in source control; this does not recover production user, listing, financial, or identity data. The Python AI script and policy are in the repository, but the checked-in backend Docker image does not package them.

## Recovery evidence

No measured RPO/RTO, production backup schedule, or restore rehearsal is claimed. The prior version's fixed RPO/RTO values and migration count were planning/snapshot statements, not verified current controls. Follow the database migration and deployment runbooks for a proposed recovery sequence, then validate it against the actual hosting provider and artifacts.
