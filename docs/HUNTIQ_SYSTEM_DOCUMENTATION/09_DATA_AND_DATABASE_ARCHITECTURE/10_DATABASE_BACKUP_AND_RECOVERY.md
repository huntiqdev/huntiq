# Database Backup and Recovery

**Source:** `backend/Dockerfile`, deployment documentation

## Current Backup Implementation

**No backup implementation exists in the application codebase.** Database backup depends entirely on the deployment platform and must be configured externally.

## Platform-Provided Backup Options

| Platform | Backup Capability |
|---------|------------------|
| **Nhost** | Automated daily backups, point-in-time recovery |
| **Render** | Daily backups with 7-day retention on paid plans |
| **Railway** | Plugin-based backup (requires configuration) |
| **Supabase** | Daily backups + WAL archiving on Pro plan |
| **Self-hosted** | Manual pg_dump or pg_basebackup + WAL archiving |

## Recovery Procedures (Manual)

### Full Database Restoration

```bash
# Restore from pg_dump backup
psql -h DB_HOST -U DB_USER -d DB_NAME < backup.sql

# Or from pg_dump custom format
pg_restore -h DB_HOST -U DB_USER -d DB_NAME backup.dump
```

### Point-in-Time Recovery (PITR)

Requires WAL (Write-Ahead Log) archiving to be configured. The process:
1. Restore base backup to a target time
2. Apply WAL archives up to the desired recovery point
3. Verify data consistency

PITR requires platform support (Nhost, Supabase Pro) or self-hosted WAL archiving to object storage (S3, GCS).

### Single Table Recovery

```bash
# Extract single table from backup
pg_restore --table=products -d DB_NAME backup.dump
```

## Recovery Testing

**No recovery testing has been performed or documented.** Recovery testing is a critical operational requirement that should be scheduled quarterly.

## Disaster Recovery Targets (Recommended)

| Metric | Target |
|--------|-------|
| Recovery Point Objective (RPO) | 24 hours max data loss |
| Recovery Time Objective (RTO) | 4 hours to production restoration |
| Backup verification | Monthly restore test |

## Migration Replay for Schema Recovery

If the data is lost but the schema state is known, the 65 migrations can be replayed:

```bash
# This recreates the schema from scratch
# Data will not be recovered — only schema structure
go run backend/cmd/api/main.go  # triggers migrate.go on startup
```

This is useful for setting up a new environment or recovering schema after catastrophic failure. It does not recover data.
