# Data Validation and Integrity

**Pillar:** 09 — Data and Database Architecture  
**Status:** PARTIALLY_IMPLEMENTED — endpoint validation and database constraints exist; live database state is unverified.  
**Sources:** migration chain, `backend/internal/handler/`, `backend/internal/repository/`

Validation is distributed across request handlers/services and PostgreSQL constraints. Rules vary by endpoint; this page does not claim a universal validation framework or that every business invariant is enforced in all layers.

Examples supported by the current source include product image signature checks for JPEG/PNG/WebP, OTP purpose and expiry checks in the relevant OTP repository, and storage of `order_requests.status` as `varchar(20)` rather than a PostgreSQL enum. Product status and availability are distinct fields. Consult the migration and owning handler/service for each specific rule.

The migration files describe intended schema changes, not the schema currently deployed. The live database and migration ledger were not inspected.
