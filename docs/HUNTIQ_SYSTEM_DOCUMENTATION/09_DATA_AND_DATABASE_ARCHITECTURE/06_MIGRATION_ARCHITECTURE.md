# Migration Architecture

**Review date:** 2026-12-19  
**Source:** `backend/internal/database/migrate.go` and checked-in SQL migrations 001–077.

## Runner behavior

HUNTIQ uses a custom Go migration runner. At startup, it validates migration filenames, acquires a PostgreSQL advisory lock, creates or reads `schema_migrations`, sorts pending filenames, executes each pending migration, and records its filename in the ledger. Most files run inside a transaction; recognized operations such as concurrent index changes or enum additions use the non-transactional path. The runner retries a failed file up to three times and stops startup with an error if it still fails.

The repository contains 77 SQL files, numbered 001–077. Migration 077 adds announcement listing constraints and an index. This is the checked-in sequence, not evidence that any particular database has applied them. The migration ledger is per database. No live migration ledger was inspected for this audit.

## Operational implications

- Review the exact pending SQL and backup state before applying to a persistent environment. Startup migration execution is an operational change.
- Confirm the migration ledger and actual schema before rollback or replay. The runner does not provide a generic down-migration sequence.
- DDL is not uniformly transactional: inspect `ValidateMigrationSQL` and the relevant SQL for concurrent indexes, `ALTER TYPE ... ADD VALUE`, and other non-transactional operations.
- Do not copy or pre-populate `schema_migrations` from documentation or another environment. A recorded version is an assertion that the migration ran.
- Later migrations may add checks, indexes, triggers, or data remapping; a baseline table count from migration 001 is not a current schema inventory.

## Version record

The ledger stores the migration filename (including `.sql`) and applied timestamp. Verify this behavior against the runner and deployed ledger before relying on it for recovery. Migration files are ordered lexicographically using zero-padded numeric prefixes.

## Review and recovery

Before a release, inspect migration contents and sequence, test against a disposable database compatible with the full historical chain, record the exact applied versions, and verify critical schema objects and data invariants. An unsuccessful attempt to create a disposable database does not validate the migration chain. For backup and restoration, use the operational runbook and retain a restore-test record; replaying all checked-in migrations is not a substitute for restoring production data.

See the [schema register](03_SCHEMA_AND_ENTITY_ARCHITECTURE/COMPLETE_SCHEMA_REGISTER.md), [transaction and concurrency notes](07_TRANSACTIONS_AND_CONCURRENCY.md), and [database backup and recovery](10_DATABASE_BACKUP_AND_RECOVERY.md).
