# Registration Validation

**Document ID:** DOC-02-01-02  
**Pillar:** 02 — User Identity and Access Management  
**Status:** PARTIALLY_IMPLEMENTED; backend validation exists. Client messages and runtime settings may differ by workflow.

## Phone Number

`ValidateEthiopianPhone` accepts Ethiopian mobile numbers in local or country-code forms, including `09…`, `+2519…`, `002519…`, `2519…`, and `9…`, then normalizes to `+2519…`. Safaricom `07…`, foreign `+` country codes, malformed numbers, and patterns classified as bogus/sequential are rejected. Two hard-coded test/demo numbers are exempt from the bogus-number heuristic.

## Marketplace PIN

`ValidateAccountPassword` requires exactly six numeric digits. It rejects a six-digit substring of the phone (forward or reversed), six-digit ascending/descending sequences, any digit used more than twice, and values with fewer than three distinct digits. This validator is applied during marketplace registration and authenticated password change.

Other reset/admin credential paths call the more general `ValidatePassword`; see [password management](../02_AUTHENTICATION/PASSWORD_MANAGEMENT.md) for that difference.

## Registration Fields

- Name, phone, and password are required. Display name defaults to name when omitted.
- Email is optional in marketplace registration; a local placeholder is generated when absent.
- Normal registration rejects submitted National ID, FIN, or legal-name fields. Identity verification is a separate workflow.
- Unified registration chooses a marketplace account role; the legacy buyer/seller routes set their corresponding role. Administrator accounts are not created through marketplace registration.

## Source Anchors

- Phone rules: `backend/pkg/validations/phone.go`
- PIN/password rules: `backend/pkg/validations/password.go`
- Registration field handling: `backend/internal/handler/auth_handler.go`, `backend/internal/service/auth_service.go`
