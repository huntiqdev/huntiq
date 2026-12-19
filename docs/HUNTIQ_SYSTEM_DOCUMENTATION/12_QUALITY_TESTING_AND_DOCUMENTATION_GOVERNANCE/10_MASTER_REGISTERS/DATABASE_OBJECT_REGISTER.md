# Database Object Register

**Review date:** 2026-12-19  
**Source:** SQL migrations in `backend/internal/database/migrations/` through 077. No live schema was queried.

## Object register

| Object class | Source location | Current interpretation |
|---|---|---|
| Tables | Baseline and incremental migrations 001–077 | Includes user/session/admin, listings/taxonomy/location, enquiry/financial/payment, contact privacy, approval, payment investigation, and operations domains. Use the [table catalog](../../09_DATA_AND_DATABASE_ARCHITECTURE/03_SCHEMA_AND_ENTITY_ARCHITECTURE/TABLE_CATALOG.md) and SQL for exact objects. |
| Enums and constrained values | Initial schema plus later `ALTER TYPE` and check constraints | Initial enum values are not a complete current list; later migrations extend or reshape status/role/tier values. |
| Views | Migrations including 038 and later schema work | Definitions and compatibility views are migration-specific. Current live view set is unverified. |
| Functions and triggers | Migrations 037 and later, including 073, 074, and 076 | Includes core data logic and append-only/self-approval protections. Current deployed trigger state is unverified. |
| Indexes and constraints | Domain migrations and integrity migrations | Includes ownership, uniqueness, search, expiry, scope, and financial integrity rules; exact definitions are in SQL. |
| Extensions | Baseline migration 001 | Extension creation is requested by the migration; actual installation/privilege is environment-specific. |
| Migration ledger | `schema_migrations`, created/used by `migrate.go` | Applied filenames are tracked per target database. No live ledger was inspected. |

## Data domains and ownership

| Domain | Representative tables/records | Owner |
|---|---|---|
| Accounts and sessions | `users`, refresh/admin sessions, `user_auth_sessions`, passkeys, OTP records | Identity and access |
| Listings and media | `products`, product images/attributes, verification documents | Marketplace |
| Taxonomy and classification | Category, alias, attribute, scheme/concept/placement/crosswalk structures | Catalog and classification |
| Locations | `location_hierarchy`, `locations`, `admin_location_assignments` | Location and admin governance |
| Enquiries and declared outcomes | `order_requests`, `transactions` | Broker and marketplace |
| Payments and finance | Payment orders, simulator decisions, verification cases/events, refund and wallet/FPA records | Finance/payment |
| Contact privacy | `user_contact_preferences`, `contact_requests` | Contact privacy |
| Admin governance | Permissions, logs, approval policies/requests/decisions, scopes | Administration/security |
| Operations and notifications | Job execution, notifications, settings, search records | Operations and platform services |

Refer to [complete schema register](../../09_DATA_AND_DATABASE_ARCHITECTURE/03_SCHEMA_AND_ENTITY_ARCHITECTURE/COMPLETE_SCHEMA_REGISTER.md), [migration architecture](../../09_DATA_AND_DATABASE_ARCHITECTURE/06_MIGRATION_ARCHITECTURE.md), and the specific migration for exact columns, keys, checks, indexes, triggers, and lifecycle. Do not reuse historical object counts as current live counts.
