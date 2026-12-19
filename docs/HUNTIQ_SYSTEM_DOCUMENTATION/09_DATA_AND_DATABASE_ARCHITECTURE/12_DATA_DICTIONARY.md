# Data Dictionary — Storage Boundaries

**Pillar:** 09 — Data and Database Architecture  
**Status:** PARTIALLY_DOCUMENTED — checked-in migrations are the schema authority; deployed types have not been inspected.  
**Sources:** migrations `001`–`078`, `backend/internal/models/`, owning repositories

This page records important storage distinctions and links to the schema catalog. It is not a generated, exhaustive inventory of every column or enum value. Use [Column Catalog](03_SCHEMA_AND_ENTITY_ARCHITECTURE/COLUMN_CATALOG.md), the constraint/relationship pages, and the migration that owns a field for exact details.

| Data concept | Persisted boundary |
|---|---|
| Product review state | Product status and availability are separate; current lifecycle vocabulary is `pending`, `approved`, `rejected`, `expired`, `sold` |
| Order request state | `order_requests.status` is `varchar(20)` with a default; handler/service vocabulary is not evidence of a PostgreSQL enum |
| Marketplace session authority | `user_refresh_tokens` stores hashed refresh-token authority and expiry/revocation state |
| Admin authentication | Admin session and passkey records are separate from marketplace refresh tokens |
| OTP cleanup | OTP codes carry purpose/status/expiry data and are cleaned by a scheduled worker for specified states/ages |
| Audit streams | `audit_logs` uses a domain discriminator for some audit records, including SMS delivery and user activity |
| Category/classification | Legacy category hierarchy and canonical classification/entity structures coexist across migrations |

Migrations describe intended schema evolution, not proof of a live deployment schema. No live catalog or migration ledger was queried for this audit.
