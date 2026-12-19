# DOC-08-04-07 | Account Takeover Prevention

**Document ID:** DOC-08-04-07  
**Pillar:** 08 — Security and Compliance  
**Domain:** Identity and Access Security  
**Implementation Status:** IMPLEMENTED (controls exist; automated detection NOT_IMPLEMENTED)  
**Version:** 1.0  
**Last Reviewed:** 2026-12-10  
**Source:** `backend/pkg/validations/phone.go`, `backend/pkg/validations/otp_limiter.go`, `backend/internal/middleware/middleware.go`

---

## 1. Bogus Phone Detection

**File:** `backend/pkg/validations/phone.go` → `IsBogusEthiopianPhone(sub string) bool`

Rejects phone numbers that are obviously synthetic or attacker-controlled:

| Rule | Example Rejected | Reason |
|------|-----------------|--------|
| All-identical suffix digits | 900000000, 911111111 | No real subscriber |
| Fewer than 3 unique digits | 912121212 | Too simple |
| Any digit appears 6+ times | 911111234 | Too repetitive |
| Two digits each 4+ times | 911112222 | Patterned |
| 4+ consecutive identical digits | 911112345 | Patterned |
| Ascending/descending run ≥6 | 912345678, 987654321 | Sequential |
| Block repetition | 12121212x | Automated |

**Exempted:** `911000000` and `911223344` (seeded test admin phones)

---

## 2. OTP Rate Limiting

**File:** `backend/pkg/validations/otp_limiter.go`

- Normal `DualOTPRepo` verification locks an individual challenge after five failed attempts for 30 minutes. It also rejects phone numbers already marked blocked.
- The legacy `UserRepo.generateOTP` path can add a number to `blocked_phones` after five lifetime OTP requests; this global block is separate from the per-challenge lock.
- `UserRepo.UnblockPhone` exists as a repository operation, but the former public `GET /api/dev/otp/unblock` route is removed and no current HTTP unblock route was found.
- The separate development OTP console requires explicit development enablement, admin authentication and permission, an allowlisted test account, and an isolated development database.

---

## 3. Admin Auth Throttling

**File:** `backend/internal/service/admin_auth_service.go`

```go
func (s *AdminAuthService) CheckThrottling(ctx context.Context, identifier, ip string) (bool, int, error) {
    failures, err := s.passkeyRepo.CountRecentFailedAttempts(ctx, identifier, ip, 5*time.Minute)
    // Returns: (blocked bool, failureCount int, error)
}
```
Counts failed auth attempts per identifier+IP in a 5-minute window.

---

## 4. Self-Ordering Prevention

**File:** `backend/internal/service/seller_service.go` → `CreateOrderRequest()`

```go
// Prevent wash trading / self-ordering
if req.BuyerID != nil && *req.BuyerID == sellerID {
    return nil, errors.New("cannot create an order request on your own product")
}
// Also check by phone number to catch unauthenticated self-orders
if sellerUser.Phone == normalizedBuyerPhone {
    return nil, errors.New("cannot create an order request on your own product")
}
```

---

## 5. Phone Registration Deduplication

**File:** `auth_service.go` → `checkExistingPhoneOnRegister()`

- If phone exists and is verified: returns "phone number already registered — please sign in"
- If phone exists and is unverified: updates the pending row with new credentials, returns `"otp_pending: ..."`
- Prevents one person from holding multiple accounts on the same phone

---

## 6. Maintenance Mode

**File:** `middleware.go` → `RequireNoMaintenance`

- Checks DB setting `maintenance_mode=true`
- Cached 10 seconds with double-check lock pattern (prevents stampede)
- Returns 503 to all non-admin requests when active
- Admin requests always bypass maintenance mode

---

## 7. Missing Controls (Future Requirements)

| Control | Status | Priority |
|---------|--------|---------|
| Automated anomaly detection (unusual login location) | NOT_IMPLEMENTED | P2 |
| Login velocity alerts | NOT_IMPLEMENTED | P2 |
| Account takeover recovery workflow | NOT_IMPLEMENTED | P1 |
| Known-compromised password check (HIBP) | NOT_IMPLEMENTED | P3 |
| Suspicious session notification to user | NOT_IMPLEMENTED | P2 |
