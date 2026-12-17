# Account and Identity Fraud

**Source:** `backend/cmd/api/routes.go`, `backend/internal/database/migrations/045_otp_security_and_phone_blocking.sql`, `backend/internal/database/migrations/053_master_account_membership_national_id_and_ultra.sql`

## Phone-Based Identity Verification

HUNTIQ uses phone numbers as primary account identifiers. OTP codes are sent to the phone number to verify ownership. This provides:
- Protection against fake email registrations
- Geographic relevance (Ethiopian phone numbers)
- A real-world identity anchor

### Phone Blocking

After repeated OTP failures, the phone number is blocked from receiving further OTPs (migration `045`). This prevents:
- Enumeration of valid phone numbers
- Automated OTP brute-force attacks
- Registration flooding

## National ID Verification (Fayda eKYC)

Migration `053_master_account_membership_national_id_and_ultra.sql` and routes:
- `POST /api/identity/verify` — submit national ID for verification
- `GET /api/identity/status` — check verification status
- `POST /api/identity/callback` — NIDP webhook callback

The Fayda integration (`NIDPEnabled`) is currently set to `false` (`nidp_provider_mode=unavailable`). When enabled, it will verify users against Ethiopia's National ID database, significantly raising the barrier for fake account creation.

## Multi-Account Prevention (Phone Uniqueness)

Phone numbers are unique per account type in the users table. A phone number cannot be registered twice as the same account type. This prevents the simplest form of multi-account abuse.

## Seller Verification Documents

Sellers can be required to upload verification documents:
- `GET /api/seller/verification/documents`
- `POST /api/seller/verification/documents`

Documents are stored in the `seller_verification_documents` table (migration `031_seller_verification_documents.sql`). Admin review confirms the documents are legitimate.

## Organization Verification

Business and government organizations register via `POST /api/organizations`. Organization members are managed separately from individual accounts. This creates a verifiable chain of accountability for business accounts.

## Known Gaps

| Gap | Description |
|-----|------------|
| No device fingerprinting | Multiple accounts can be created from the same device |
| No cross-account graph analysis | Collusion networks between accounts not detected |
| NIDP integration not active | National ID verification bypassed for all accounts currently |
| Organization documents | Business verification documents not yet requiring government registration proof |
