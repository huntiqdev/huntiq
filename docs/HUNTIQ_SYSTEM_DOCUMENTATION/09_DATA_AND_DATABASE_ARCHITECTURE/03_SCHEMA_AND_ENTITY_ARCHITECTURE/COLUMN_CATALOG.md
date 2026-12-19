# Column Catalog — Key Storage Fields

**Pillar:** 09 — Data and Database Architecture  
**Status:** PARTIALLY_DOCUMENTED — this is a curated field index from checked-in migrations and source, not an exhaustive or live-schema dump.  
**Sources:** `backend/internal/database/migrations/001_schema.sql`–`078_taxonomy_seed_guard.sql`, `backend/internal/models/`, owning repositories

Use the migration that introduces or alters a field as the schema authority. Later migrations may rename, constrain, repurpose, or supplement earlier columns. The deployed PostgreSQL catalog and migration ledger were not queried for this audit.

| Entity/table | Key fields and boundary | Notes |
|---|---|---|
| `users` | `id`, `phone`, `email`, `role`, membership/identity fields | Phone and role have a compound uniqueness rule in migration 036; do not infer biometric or external identity verification from a local status field. |
| `products` | `id`, `seller_id`, `status`, `listing_type`, `price`, `is_available`, `category_id`, `category_hierarchy_id`, `location_id`, `location_hierarchy_id` | Legacy category/location references coexist with hierarchy/classification fields. Check migrations and repository queries before treating similarly named IDs as interchangeable. |
| `transactions` | `id`, `product_id`, `user_id`, `seller_id`, `amount`, `status` | A financial/reporting record is distinct from an order request, listing fee review, or verified external settlement. |
| `order_requests` | Request, product, buyer, and status fields | Represents buyer enquiry/intent; it is not a completed sale or payment. Confirm exact columns from its owning migration. |
| `user_refresh_tokens`, `global_active_sessions` | Hashed refresh authority and per-user active-session authority | Marketplace session records are distinct from admin passkey/session records. |
| `admin_permissions`, `admin_sessions`, `admin_passkeys` | Permission grants, admin session state, and registered credentials | These records serve different authorization/authentication purposes. |
| `category_hierarchy`, canonical classification/entity tables | Parent/slug/name fields and canonical entity/relationship data | Legacy hierarchy and canonical classification structures coexist; aliases and redirects are separate mappings. |
| `location_hierarchy` | Parent, location type, names/slugs, active state and coordinates where defined | Location assignment and product location fields use explicit relationships; names or IDs from separate hierarchies are not interchangeable. |
| `audit_logs` | Domain discriminator, actor/target references, event payload and timestamps | A polymorphic audit table stores selected event families; it is not the sole record for every audit domain. |

This page intentionally omits exhaustive types, defaults, nullability, and enum members. Use migrations and the database validation tooling to establish those details for a specific schema revision.
