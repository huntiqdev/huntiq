# National ID Verification

**Document ID:** 02/04/NATIONAL_ID_VERIFICATION  
**Pillar:** 02 — User Identity and Access Management  
**Status:** NOT_IMPLEMENTED (Fayda service UNAVAILABLE)

## Purpose

National ID verification extends phone-based identity with a government-issued document check. It answers the question: "Is this phone number registered to the same person whose national ID they claim to hold?"

This level of verification is important for:
- High-value transactions where counterparty trust is critical
- Employer verification for job posting credibility
- Business entity verification
- Reducing fraud in the broker connection flow

## Verification Requirements

For national ID verification, the user must provide:
- Their Fayda National ID number (assigned by NIDP Ethiopia)
- Consent to the platform checking this ID against NIDP records

The platform does NOT store a copy of the national ID document. It only records the verification outcome (verified/not verified) and a reference code from the Fayda API.

## Acceptance Criteria

When implemented, national ID verification must:
- Complete within 30 seconds under normal network conditions
- Return a clear success or failure response
- Not expose the contents of the NIDP record to the platform (privacy-by-design)
- Record only the verification outcome and timestamp in the HUNTIQ database
- Require user consent before making any NIDP API call
- Allow users to skip national ID verification without losing access to phone-verified features

## Verification Levels

HUNTIQ defines two verification levels:

| Level | Mechanism | Current Status |
|---|---|---|
| L1: Phone Verified | Phone OTP confirmed | IMPLEMENTED |
| L2: ID Verified | Fayda national ID cross-check | NOT_IMPLEMENTED |

L2 verification will unlock additional features such as:
- Higher trust badge on listing and profile
- Reduced broker commission rate (pending business decision)
- Access to high-value transaction categories

## Privacy Considerations

National ID verification is subject to Ethiopian data protection requirements. The implementation must:
- Obtain explicit, informed consent before each verification attempt
- Not transmit national ID numbers over unencrypted connections
- Provide users with the right to withdraw their ID verification status (deletion requires NIDP confirmation)
- Log all verification attempts with minimal PII retention

## Future Implementation Path

1. Fayda API access is granted to HUNTIQ
2. Environment variables configured (`FAYDA_API_URL`, `FAYDA_API_KEY`, `FAYDA_ENABLED=true`)
3. Identity handler activated in `backend/internal/handler/identity_handler.go`
4. UI verification flow enabled in account settings
5. L2 trust badge displayed on verified users' public profiles
6. Commission rate adjustment for L2-verified sellers applied
