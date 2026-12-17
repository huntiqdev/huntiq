# DOC-08-08-04 | Payment and Transaction Fraud

**Document ID:** DOC-08-08-04 | **Pillar:** 08 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10  
**Source:** `backend/internal/service/payment_service.go`, `backend/internal/service/referral_service.go`

---

## 1. Currency Tolerance Check

**Location:** `payment_service.go` → `validateProviderPayment()`

Tolerance = 0.1% (not 10%). If provider-reported amount deviates more than 0.1% from expected → payment rejected.  
Constant: `SettingCurrencyTolerancePercent = "currency_tolerance_percent"`, default 0.1.

## 2. Demo Mode Protection

`payment_operating_mode = demo` (current live value):
- `demo_mock` webhooks disabled from processing
- Manual verify blocked for unconfigured providers
- Orders recorded but no real money moves

## 3. Idempotency

`payment_provider_reference_claims` table prevents duplicate webhook processing.  
`FulfillmentStatus == "completed"` check prevents double-fulfillment.

## 4. Webhook Signature Verification

Telebirr webhooks verified via HMAC-SHA256:
```go
func (s *TelebirrService) ComputeHMACSignature(payload []byte) string
// expectedSig := s.ComputeHMACSignature(rawBody)
// if !hmac.Equal([]byte(sig), []byte(expectedSig)) → reject
```

## 5. Referral Commission Fraud Prevention

**Anti-pattern blocked:** Create fake upgrades → earn commission → get refund → keep commission  
**Prevention:** Commission recorded as `pending` during holding period. Reversal possible before withdrawal.

Normal buyers (tier=normal) generate **zero commission** for inviter — prevents fake account farms upgrading just to trigger commissions.

## 6. Transaction Type: Declaration vs Verified Payment

Transactions in `transactions` table represent seller-declared completions of marketplace orders, **not** verified payment receipts. Financial reconciliation happens separately via the payment_orders system for membership fees and listing fees only.

This is by design — HUNTIQ is a broker, not a payment processor for goods.

## 7. Missing Controls

| Control | Priority |
|---------|---------|
| Automated payment anomaly detection | P2 |
| Chargeback/dispute tracking linked to payment orders | P2 |
| Duplicate listing fee detection | P2 |
