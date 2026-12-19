# Database Access Security

**Pillar:** 08 — Security and Compliance  
**Status:** PARTIALLY_IMPLEMENTED — application connection and parameter binding are present; deployment and least-privilege state are unverified.  
**Sources:** `backend/internal/config/config.go`, `backend/internal/database/db.go`, `backend/internal/repository/`

## Connection and pool

`Config.DSN()` uses `DATABASE_URL` when supplied; otherwise it builds a DSN from database fields including `DB_SSLMODE`. The field-based `DB_SSLMODE` default is `disable`, so encrypted database transport must be confirmed from the actual connection string and deployment. Pool defaults are up to 25 connections and a minimum of 5, with 30-minute max lifetime and 5-minute idle time. Test configuration uses smaller pool values.

## Access controls

The Go application connects using configured database credentials. The reviewed migration tree contains no PostgreSQL row-level security policies; application authorization is therefore a critical boundary for user-scoped access. Live DB roles and grants were not inspected.

Repositories use pgx query APIs with bound parameters in reviewed paths. This is not a claim that every SQL construction site across the repository has been independently audited.

## Redis and AI process

`cache.New` uses Redis when `REDIS_ADDR` is configured and reachable; otherwise it falls back to an in-memory cache. The application injects this cache into selected product/category handlers. No Redis-backed rate limiter or session authority was established in the reviewed path. Live Redis configuration and access controls were not inspected.

The Python AI process does not connect to PostgreSQL. It is launched with the parent process environment and receives the internal token and optional Gemini key; OS-level separation should not be described as withholding inherited environment variables.
