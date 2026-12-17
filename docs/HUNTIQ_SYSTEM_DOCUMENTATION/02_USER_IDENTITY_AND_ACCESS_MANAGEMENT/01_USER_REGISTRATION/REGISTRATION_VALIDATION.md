# DOC-02-01-02 | Registration Validation
**Document ID:** DOC-02-01-02 | **Pillar:** 02 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10  
**Source:** `backend/pkg/validations/phone.go`, `backend/pkg/validations/password.go`

## Phone Validation Rules
1. Accepts: `09xxxxxxxx`, `+2519xxxxxxxx`, `2519xxxxxxxx`, `9xxxxxxxx`
2. Rejects: Safaricom `07xxx`
3. Rejects: foreign country codes (non-+251)
4. Normalizes to: `+2519xxxxxxxx`
5. Bogus detection: same-digit patterns, sequential, repetitive blocks
6. Test phone exemption: `911000000`, `911223344`

## Password Validation Rules (6-digit PIN)
1. Exactly 6 numeric digits
2. No phone number substring (forward or reversed)
3. No consecutive ascending (123456)
4. No consecutive descending (654321)
5. No digit repeated >2 times
6. At least 3 distinct digits

## Other Validations
- Name and display_name: required, non-empty
- Email: optional, placeholder generated if missing
- National ID fields rejected during registration (collected separately via KYC flow)
- Role: forced to "seller" or "buyer" (admin accounts never created via this endpoint)

## Error Response Format
Validation errors return structured error codes (i18n-compatible keys):
```json
{ "error": "account_password_consecutive", "success": false }
```
Frontend translates via `pkg/validations/password.go` → `PasswordErrorMessage()`
