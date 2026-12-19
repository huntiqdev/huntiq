# Data Normalization

**Pillar:** 09 — Data and Database Architecture  
**Status:** PARTIALLY_DOCUMENTED — the schema combines canonical and compatibility structures; a repository-wide normal-form assessment is not claimed.  
**Sources:** migration history, `backend/internal/models/`, `backend/internal/repository/`

The database has evolved through incremental migrations and includes canonical category/classification structures alongside compatibility tables and columns. `users` holds multiple account roles; `products` stores marketplace listings and category/location references; `order_requests`, `transactions`, and payment records serve distinct workflows. Generic `audit_logs` uses a domain discriminator for multiple audit streams.

Some values are intentionally copied into workflow records as snapshots, while other data is joined from reference tables. The schema has not been formally proven to meet a global 3NF target. Consult the column catalog and migration chain for actual relationships and types; do not infer normalization from table names alone.
