# Table Catalog

**Source:** checked-in SQL migrations 001–077. This is a repository schema reference, not a live database inventory.

## Baseline Table Inventory

The sections below summarize the schema documented by earlier migrations. For exact columns, constraints, indexes, and later changes, read the SQL migration files; no live schema was queried.

The original core inventory is defined in `001_schema.sql`; later migrations add tables and attributes. New tables introduced by this work are listed below.

Migration `067_contact_privacy_requests.sql` adds the following two tables:

| Table | PK | Description |
|-------|-----|------------|
| `user_contact_preferences` | `user_id` | Owner-controlled phone visibility and verified-requester requirement; absent rows behave as private |
| `contact_requests` | `id BIGSERIAL` | Audited phone access requests with owner decisions, optional product context, and a seven-day expiry |

### Core User and Account Tables

| Table | PK | Description |
|-------|-----|------------|
| `users` | `id SERIAL` | All user accounts (sellers, buyers, admins share this table with role discriminator) |
| `user_capabilities` | `id SERIAL` | Feature capabilities per user (e.g., can_post_job, can_post_service) |
| `user_refresh_tokens` | `id SERIAL` | Long-lived refresh tokens for session management |
| `user_tier_history` | `id SERIAL` | History of seller/buyer tier changes |
| `user_warnings` | `id SERIAL` | Admin-issued user warnings |
| `user_activity_logs` | `id SERIAL` | User activity tracking |
| `upgrade_requests` | `id SERIAL` | Seller/buyer tier upgrade requests |
| `buyer_tier_payments` | `id SERIAL` | Payments for buyer tier upgrades |
| `invitation_requests` | `id SERIAL` | Platform invitation system |

### Admin Tables

| Table | PK | Description |
|-------|-----|------------|
| `admin_passkeys` | `id SERIAL` | WebAuthn passkey credentials for admin users |
| `admin_permissions` | `(admin_id, permission)` | Admin permission assignments |
| `admin_sessions` | `id SERIAL` | Admin login sessions |
| `admin_auth_attempts` | `id SERIAL` | Admin authentication attempt log |
| `admin_auth_challenges` | `id SERIAL` | WebAuthn challenge storage |
| `admin_reauth_tokens` | `id SERIAL` | Tokens for admin re-authentication |
| `admin_logs` | `id SERIAL` | Admin action audit log |
| `admin_notifications` | `id SERIAL` | Admin notification inbox |

### Product and Listing Tables

| Table | PK | Description |
|-------|-----|------------|
| `products` | `id SERIAL` | Core product/listing table |
| `product_images` | `id SERIAL` | Product image references |
| `product_attributes` | `id SERIAL` | Product-specific attribute values |

### Category and Classification Tables

| Table | PK | Description |
|-------|-----|------------|
| `category_hierarchy` | `id SERIAL` | Multi-level category tree |
| `category_aliases` | `id SERIAL` | Alternative names and i18n translations |
| `category_attributes` | `id SERIAL` | Attribute definitions per category |
| `category_redirects` | `id SERIAL` | Old slug → new slug redirects |
| `attribute_definitions` | `id SERIAL` | Global attribute definitions |

### Location Tables

| Table | PK | Description |
|-------|-----|------------|
| `location_hierarchy` | `id SERIAL` | Full hierarchical location tree (regions, zones, woredas) |
| `locations` | `id SERIAL` | Flattened location reference table |

### Commerce Tables

| Table | PK | Description |
|-------|-----|------------|
| `order_requests` | `id SERIAL` | Buyer-to-seller order requests |
| `transactions` | `id SERIAL` | Completed financial transactions |
| `refund_requests` | `id SERIAL` | Refund requests from buyers/sellers |

### Payment Tables

Added by migration `046_unified_payments_and_accounting_architecture.sql`. Includes payment orders, Telebirr integration tables, wallet ledger, and commission accounting.

### Financial (FPA) Tables

| Table | Description |
|-------|------------|
| `financial_actuals` | Recorded revenue actuals |
| `financial_assumptions` | Configurable planning assumptions |
| `financial_audit_logs` | Financial change audit |
| `financial_scenarios` | Named planning scenarios |
| `financial_tax_rules` | Tax rate configuration |

### Communication Tables

| Table | Description |
|-------|------------|
| `notifications` | User notification inbox |
| `admin_notifications` | Admin notification inbox |

### Auth and Security Tables

| Table | Description |
|-------|------------|
| `otp_codes` | Encrypted OTP codes with expiry |
| `abuse_reports` | User-submitted abuse reports |
| `account_appeals` | Account restriction appeals |

### Analytics and Operations

| Table | Description |
|-------|------------|
| `search_analytics` | Search query tracking |
| `job_execution_log` | Background job execution history |
| `schema_migrations` | Applied migration tracking |
| `platform_settings` | Key-value platform configuration |
| `settings_change_log` | Settings change audit |
| `hero_banners` | Homepage banner management |

### Classification System Tables

Added by migrations `042`–`050`, `059`–`064`. Includes universal classification schemes, concepts, placements, and cross-category canonical entities.

### Referral Tables

| Table | Description |
|-------|------------|
| `referral_commissions` | Referral commission records |
| `referral_withdrawals` | Commission withdrawal requests |

### Seller Verification

| Table | Description |
|-------|------------|
| `seller_verification_documents` | Verification document uploads |

### Audit Tables

| Table | Description |
|-------|------------|
| `taxonomy_audit_logs` | Category taxonomy change audit |
| `settings_change_log` | Platform settings change audit |
| `financial_audit_logs` | Financial data change audit |


## Tables introduced or extended by migrations 066–077

| Table | Primary key | Purpose and relationships | Constraints/indexes and data handling | Owner |
|---|---|---|---|---|
| `user_contact_preferences` | `user_id` → `users.id` | Owner-controlled phone visibility and verified-requester preference. | Visibility is constrained to `private`, `approval`, or `public`; default is private. Treat preference as privacy-sensitive. | Contact privacy |
| `contact_requests` | `id` | Requester asks an owner for phone access, optionally for a product. | Owner/requester reference users; self-request prohibited; status constrained; pending duplicates limited by partial unique index; expiry indexed and defaults to seven days. | Contact privacy |
| `user_auth_sessions` | `user_id` → `users.id` | Central authoritative session hash/generation/expiry per account. | Unique session hash; one row per user; linked to refresh/admin session records by migration 068. Session hashes are security-sensitive. | Identity/session |
| `admin_location_assignments` | `id` | Time-bounded location scope grants for administrator identities. | References admin/user and `location_hierarchy`; validity and revocation checks; active and location indexes. Assignment history is authorization-sensitive. | Admin governance |
| `admin_approval_policies` | `action_key` | Action-specific target, request/approval permissions, risk level, quorum, and version. | Seeded policies; numeric and status checks. Policy edits need a separately authorized workflow not currently available in the UI. | Admin governance |
| `admin_approval_requests` | `id` | Requester, exact target, reason, evidence references, policy snapshot, quorum, status, and correlation/idempotency data. | Foreign keys to policy and users; bounded fields/checks; unique correlation/idempotency; indexed by status/requester/action. | Admin governance |
| `admin_approval_decisions` | `id` | Per-admin approve/reject decision for a request. | Unique approver per request; requester cannot decide own request; update/delete prevented by trigger. | Admin governance |
| `payment_simulator_decisions` | `id` | Append-only development simulator decision associated with a payment order and admin. | One decision per payment order; action constraint; update/delete prevented; never evidence of received funds. | Development payment |
| `payment_verification_cases` | `id` | User reference claim and independent evidence/reviewer workflow for a payment order. | References order and user; limits open cases; evidence fields and two-reviewer condition for verified state; includes duplicate-claim relation. Contains financial evidence metadata. | Payment verification |
| `payment_manual_reference_claims` | `(provider_code, reference_normalized)` | Canonical first claim for duplicate reference detection. | Composite primary key and restrictive reference to first case. | Payment verification |
| `payment_verification_events` | `id` | Append-only case event history attributed to exactly one user or admin. | Actor XOR check; case foreign key; mutation blocked by trigger; details JSON must be an object. | Payment verification |

Migrations 074–076 add columns to `payment_orders`; consult those migrations before interpreting provider, simulator, user-submitted, or settlement references. Migration 075 updates SMS provider configuration but does not establish provider connectivity. Migration 068 leaves historic refresh/admin rows in place while establishing the shared session authority. Migration 077 changes product constraints for announce listings and adds a partial listing-type index; it introduces no table.
