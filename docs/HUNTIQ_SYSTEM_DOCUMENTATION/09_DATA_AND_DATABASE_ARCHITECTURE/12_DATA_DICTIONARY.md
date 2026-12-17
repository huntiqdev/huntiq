# Data Dictionary

**Source:** `backend/internal/database/migrations/001_schema.sql`

## Enumerated Type Definitions

### seller_tier / buyer_tier

| Value | Meaning |
|-------|---------|
| `normal` | Default free tier |
| `gold` | Paid mid-tier with expanded listing quota |
| `premium` | Paid top-tier with maximum quota and features |

Note: ULTRA is a workspace-based enterprise tier (migration `052`), not an ENUM value in `seller_tier`.

### admin_role

| Value | Meaning |
|-------|---------|
| `normal` | Standard admin with assigned permissions |
| `super` | Elevated admin with broader permissions |
| `platform_owner` | Highest privilege; can ban users |
| `platform_admin` | High privilege; can repair system health |
| `security_admin` | Security-focused admin role |
| `operations_admin` | Infrastructure and operations focused |
| `moderator` | Content moderation role |
| `support_agent` | Customer support role |

The 30 enterprise admin roles (documented in Pillar 02) are assigned through the `admin_permissions` table, not through this ENUM. The ENUM provides broad role categories; granular permissions are strings.

### product_condition

| Value | Meaning |
|-------|---------|
| `new` | Never used, in original packaging |
| `like_new` | Used but in excellent condition |
| `good` | Normal wear; fully functional |
| `fair` | Noticeable wear; functional |
| `poor` | Heavy wear; may need repair |

### product_status

| Value | Meaning |
|-------|---------|
| `pending` | Awaiting admin approval |
| `approved` | Visible to public |
| `rejected` | Declined by admin; not visible |
| `expired` | Listing period ended |
| `sold` | Marked sold by seller |

### transaction_status

| Value | Meaning |
|-------|---------|
| `pending` | Transaction recorded; awaiting verification |
| `completed` | Admin-verified transaction |
| `cancelled` | Transaction cancelled |

### order_status

Persisted type note (verified): `order_requests.status` is a `varchar(20)` column with default `pending` (migration `022_order_requests.sql`), transitioned by handler logic; the `order_status` ENUM below documents the canonical value vocabulary used by handlers and the API layer.

| Value | Meaning |
|-------|---------|
| `pending` | Order placed; awaiting seller response |
| `accepted` | Seller accepted the order |
| `declined` | Seller declined |
| `completed` | Order fulfilled |
| `cancelled` | Cancelled by buyer or seller |

### admin_action

| Value | Context |
|-------|---------|
| `approve` | Product/document approval |
| `reject` | Product/document rejection |
| `flag` | Content flagged for review |
| `edit` | Admin made an edit |
| `delete` | Admin deleted content |
| `note` | Admin added a note |
| `activate` | Account activated |
| `deactivate` | Account deactivated |
| `tier_change` | User tier changed |
| `permission_change` | Admin permission changed |
| `create` | New entity created |
| `setting_change` | Platform setting changed |
| `invitation` | Invitation sent |

### listing_type

| Value | Meaning |
|-------|---------|
| `sale` | Item for sale (one-time purchase) |
| `rent` | Item for rent (recurring rental) |

### rental_duration_unit

| Value | Meaning |
|-------|---------|
| `hour` | Per-hour rental |
| `day` | Per-day rental |
| `week` | Per-week rental |
| `month` | Per-month rental |
| `year` | Per-year rental (long-term lease) |

## Standard Column Conventions

| Convention | Description |
|-----------|------------|
| `id SERIAL PRIMARY KEY` | All standard tables use auto-increment integer PK |
| `created_at TIMESTAMPTZ DEFAULT NOW()` | Record creation timestamp |
| `updated_at TIMESTAMPTZ` | Auto-updated by trigger on modification |
| `is_active BOOLEAN DEFAULT true` | Soft-delete flag |
| `_id` suffix | FK column pointing to another table |
| `_hash` suffix | Hashed/encrypted value (not raw) |
| `_at` suffix | Timestamp column |
