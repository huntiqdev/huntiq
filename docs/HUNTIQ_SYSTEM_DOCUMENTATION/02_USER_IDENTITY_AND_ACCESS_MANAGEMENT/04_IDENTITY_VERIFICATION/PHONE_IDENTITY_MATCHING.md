# Phone Evidence and National ID Reconciliation

**Document ID:** 02/04/PHONE_IDENTITY_MATCHING  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIALLY_IMPLEMENTED; PROVIDER DEPENDENT

## What phone OTP establishes

The normal SMS OTP flow proves that someone completing the flow could receive a code at the supplied number. It does not establish legal ownership of the SIM or the subscriber's identity. Registration OTP state is stored on the user record as `otp_verified`; it is separate from national identity verification.

## Phone comparison in the NIDP flow

After a signed provider callback reports a verified identity, HUNTIQ validates and normalizes the provider phone and the account phone for comparison. If they match, the user must complete an isolated National ID OTP sent to the provider-registered number before the identity session is marked verified.

If the numbers differ, HUNTIQ starts a 30-minute reconciliation session. It sends one normal SMS OTP to the existing HUNTIQ number and a separate National ID OTP to the provider number. The authenticated user can submit either proof separately; reconciliation completes only after both have passed. Finalization checks for a conflicting HUNTIQ account before replacing the account phone. A conflict stops the change; the code does not merge accounts or silently transfer the number.

The reconciliation flow is part of identity verification. The inspected routes do not expose a general self-service phone-change endpoint or the former admin-assisted workflow described in this page's earlier version.

## Data and implementation references

- Registration OTP state: `users.otp_verified`
- Identity status and verified phone fields: `users.identity_verification_status`, `identity_verified`, `phone_verified_at`, and integrated-phone fields
- Identity and reconciliation session payloads: `verification_sessions`
- Initiation, provider comparison and OTP sequence: `backend/internal/service/nidp_service.go`
- Duplicate check and final phone update: `backend/internal/repository/nidp_repo.go`
- User endpoints: `POST /api/identity/verify`, `GET /api/identity/status`, `POST /api/identity/otp/verify`, and `POST /api/identity/reconciliation/verify`

The provider portion remains dependent on a configured and authorized external NIDP service. Normal phone OTP should not be described as Fayda matching or legal identity proof.
