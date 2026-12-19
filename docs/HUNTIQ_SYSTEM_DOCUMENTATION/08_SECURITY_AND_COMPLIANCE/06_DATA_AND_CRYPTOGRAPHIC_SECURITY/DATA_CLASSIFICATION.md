# Data Classification

**Source:** `backend/internal/database/migrations/`, `backend/internal/models/`

## Data Classification Framework

HUNTIQ data is classified into four sensitivity levels:

### Level 1: Public Data

Data freely visible to all users, including anonymous visitors.

| Data Type | Storage |
|-----------|---------|
| Product listings (title, price, category, location, condition) | `products` table |
| Category hierarchy | `category_hierarchy` table |
| Location hierarchy | `location_hierarchy` / `locations` tables |
| Hero banners | `hero_banners` table |
| Platform settings (public subset) | `platform_settings` table |
| AI chat responses | In-memory only; not persisted |

### Level 2: User-Owned Private Data

Data visible only to the authenticated owner and authorized admins.

| Data Type | Storage | Access Control |
|-----------|---------|---------------|
| Phone numbers | `users` table | RequireAuth + owner check |
| Email addresses | `users` / `sellers` / `buyers` tables | RequireAuth + owner check |
| Order history | `order_requests` table | RequireAuth + owner check |
| Wallet balance and ledger | `financial_actuals` / wallet tables | RequireAuth + owner check |
| Referral earnings | `referral_tables` | RequireAuth + owner check |
| OTP challenges | Normal SMS hashes and legacy OTP fields in `otp_codes`; password-recovery and National ID sessions are stored separately | Purpose-specific verification services; do not treat all OTP values as decryptable |

### Level 3: Business-Sensitive Data

Data visible to authorized admins based on their permission set.

| Data Type | Permission Required |
|-----------|-------------------|
| All seller/buyer accounts | `sellers` permission |
| Transaction records | `transactions` permission |
| Financial forecasts and actuals | `finance` / `profit` permission |
| System health data | `operations` / `settings` permission |
| Analytics heatmaps | `analytics` permission |
| Verification documents | `sellers` permission |

### Level 4: Highly Sensitive / Secrets

Data that must never appear in logs, responses, or error messages.

| Data Type | Protection |
|-----------|-----------|
| `JWT_SECRET` | Environment variable only |
| `OTP_ENCRYPT_KEY` | Environment variable only |
| `GEMINI_API_KEY` | Environment variable; not passed to Python in logs |
| `TELEBIRR_APP_KEY` | Environment variable only |
| `NIDP_CLIENT_SECRET` | Environment variable only |
| bcrypt password hashes | Never returned in API responses |
| WebAuthn private keys | Never leave hardware authenticator |
| AI internal auth token | In-memory; not logged or persisted |

## PII Handling Summary

| PII Type | Collected | Encrypted at Rest | Shared with AI |
|---------|-----------|------------------|----------------|
| Phone number | Yes | Via OTP encryption | No |
| Email | Yes | No (hashed passwords only) | No |
| National ID (Fayda) | Yes (when verified) | In KYC service | No |
| Payment transaction data | Yes | Via DB encryption | No |
| Chat messages | No (not persisted) | N/A | Yes (in-session only) |

## National ID (NIDP/Fayda) Data

Fayda national ID verification data is handled by the identity service (`IdentityHandler`, `MembershipHandler`). The NIDP integration is currently `nidp_provider_mode=unavailable` per the `.env` file. KYC data classification applies when the integration becomes active.
