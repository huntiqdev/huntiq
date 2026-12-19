# Pillar 09 — Data and Database Architecture

**Review date:** 2026-12-18  
**Source:** Checked-in PostgreSQL migrations, `backend/internal/database/`, and repository configuration.

## Overview

PostgreSQL is the application's primary persistent data store. SQL migrations 001–077 define the intended checked-in schema and are tracked per database by `schema_migrations`. The live schema and migration ledger were not inspected, so this index does not assert that the full sequence is applied. Optional Redis code is not the source of record.

## Documents

| File | Purpose |
|---|---|
| `01_DATABASE_OVERVIEW.md` | Database connection and storage boundary |
| `02_DATABASE_TECHNOLOGY_INVENTORY.md` | Database technologies and extension evidence |
| `03_SCHEMA_AND_ENTITY_ARCHITECTURE/` | Schema register, table catalog, relationships, and ERD |
| `04_DATA_NORMALIZATION.md` | Data modeling decisions and compatibility structures |
| `05_INDEXES_AND_QUERY_OPTIMIZATION.md` | Checked-in index definitions and query considerations |
| `06_MIGRATION_ARCHITECTURE.md` | Runner behavior and migration verification |
| `07_TRANSACTIONS_AND_CONCURRENCY.md` | Transaction and concurrency boundaries |
| `08_DATA_VALIDATION_AND_INTEGRITY.md` | Constraints and application validation |
| `09_DATA_LIFECYCLE_AND_RETENTION.md` | Data lifecycle and known retention gaps |
| `10_DATABASE_BACKUP_AND_RECOVERY.md` | Required backup/recovery evidence and gaps |
| `11_DATABASE_PERFORMANCE.md` | Pool/query performance requirements; measured results only when available |
| `12_DATA_DICTIONARY.md` | Types and canonical field terminology |

## Evidence boundary

Migration files document intended schema changes. They do not prove live table counts, seed-data completeness, applied migration state, backup health, or production performance. Use [`COMPLETE_SCHEMA_REGISTER.md`](03_SCHEMA_AND_ENTITY_ARCHITECTURE/COMPLETE_SCHEMA_REGISTER.md) and [`TABLE_CATALOG.md`](03_SCHEMA_AND_ENTITY_ARCHITECTURE/TABLE_CATALOG.md) as source-file references and verify runtime facts against the intended database before operational changes.
