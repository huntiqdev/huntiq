# Table Catalog

**Source:** `backend/internal/database/migrations/001_schema.sql`

## Complete Table List (61 Tables)

All tables are defined in `001_schema.sql`. Attributes are added in subsequent migration files.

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
