# Pillar 09 — Data and Database Architecture: Domain Index

**Source:** `backend/internal/database/migrations/` (65 files), `backend/internal/database/db.go`, `backend/internal/database/migrate.go`

## Overview

HUNTIQ uses PostgreSQL as its sole persistent data store. The database schema is managed through 65 ordered migration files. The database contains 61 tables, 22 views, 20 triggers, and several PostgreSQL extensions (pg_trgm, ltree, uuid-ossp, unaccent, btree_gist).

## Documents in This Pillar

| File | Description |
|------|-------------|
| `01_DATABASE_OVERVIEW.md` | Technology choices, extensions, connection config |
| `02_DATABASE_TECHNOLOGY_INVENTORY.md` | Full tech stack for data layer |
| `03_SCHEMA_AND_ENTITY_ARCHITECTURE/` | Schema design, table catalog, relationships |
| `04_DATA_NORMALIZATION.md` | Normalization approach and denormalization decisions |
| `05_INDEXES_AND_QUERY_OPTIMIZATION.md` | Indexes including trigram, GiST, and B-tree |
| `06_MIGRATION_ARCHITECTURE.md` | Migration system, ordering, and execution |
| `07_TRANSACTIONS_AND_CONCURRENCY.md` | Transaction patterns and concurrency controls |
| `08_DATA_VALIDATION_AND_INTEGRITY.md` | CHECK constraints, FK constraints, enums |
| `09_DATA_LIFECYCLE_AND_RETENTION.md` | Data lifecycle management |
| `10_DATABASE_BACKUP_AND_RECOVERY.md` | Backup strategy and recovery procedures |
| `11_DATABASE_PERFORMANCE.md` | Performance tuning and connection pooling |
| `12_DATA_DICTIONARY.md` | Enum types and standard data definitions |

## Key Facts

| Metric | Value |
|--------|-------|
| Database engine | PostgreSQL |
| Total migrations | 65 |
| Application tables | 61 |
| Views | 22+ |
| PostgreSQL extensions | 5 (pg_trgm, btree_gist, unaccent, uuid-ossp, ltree) |
| Connection driver | pgx v5.12.0 |
| Connection pool | pgxpool |
| Max connections | 25 (configurable via `DB_MAX_CONNS`) |
| Min connections | 5 (configurable via `DB_MIN_CONNS`) |
