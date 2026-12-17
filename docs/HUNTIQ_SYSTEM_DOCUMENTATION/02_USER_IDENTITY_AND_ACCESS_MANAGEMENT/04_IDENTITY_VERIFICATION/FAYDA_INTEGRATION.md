# Fayda Integration

**Document ID:** 02/04/FAYDA_INTEGRATION  
**Pillar:** 02 — User Identity and Access Management  
**Status:** UNAVAILABLE

## What Is Fayda

Fayda is Ethiopia's National ID system (also known as NIDP — National Identification and Documentation Programme). It provides digital identity services for Ethiopian citizens, including identity verification APIs that third-party platforms can use for KYC (Know Your Customer) purposes.

## Integration Design

HUNTIQ has designed and partially implemented an integration with Fayda. The integration point exists in the codebase at `backend/internal/handler/identity_handler.go`.

The intended flow is:

1. User navigates to identity verification in their account settings.
2. User enters their Fayda National ID number.
3. HUNTIQ backend sends a verification request to the Fayda API with the national ID number and the user's registered phone number.
4. Fayda confirms (or denies) that the national ID number matches a verified Ethiopian citizen record.
5. If confirmed: the user's account is marked as `nationally_verified`, unlocking higher trust features.
6. If denied: the user's account retains phone-only verification status.

## Current Status

**UNAVAILABLE** — The Fayda/NIDP external API is not currently accessible from the HUNTIQ backend environment. This may be due to:
- API not being publicly available yet
- Credential/authorization requirements that have not been fulfilled
- Geographic or network restrictions

The integration code exists but is dormant. The UI may show an "Identity Verification" option that is disabled or returns a "Service temporarily unavailable" message.

## Impact of Unavailability

Without Fayda verification:
- Users are verified only by phone OTP (one-factor identity: possession of a SIM)
- No national ID cross-check is performed
- Trust signals are weaker for high-value transactions
- Users flagged for identity disputes cannot be resolved through automated ID checking

## Activation Requirements

To activate the Fayda integration when the service becomes available:

1. Obtain API credentials from NIDP Ethiopia
2. Set the following environment variables:
   - `FAYDA_API_URL` — The Fayda API base URL
   - `FAYDA_API_KEY` — The API authentication credential
   - `FAYDA_ENABLED` — Set to `true` to activate the integration
3. Test in a sandbox environment before enabling in production
4. Enable the UI flow for "National ID Verification" in account settings

## Related Documents

- `NATIONAL_ID_VERIFICATION.md` — Requirements for the KYC flow
- `PHONE_IDENTITY_MATCHING.md` — How phone numbers are matched to identity records
- `VERIFICATION_LIFECYCLE.md` — States of a user's verification journey
