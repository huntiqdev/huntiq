# Payment Architecture
> Complete payment system. Source-verified. 2026-12-10.

---

## Payment Provider

**Provider:** Telebirr (Ethiopia's leading mobile money service by Ethio Telecom)  
**Current mode:** `demo` (platform_settings.payment_operating_mode)  
**Currency:** ETB (Ethiopian Birr) exclusively

---

## Payment Order Types

| Type | Constant | Trigger |
|------|----------|---------|
| `tier_upgrade` | `OrderTypeTierUpgrade` | User upgrades seller/buyer tier |
| `listing_fee` | `OrderTypeListingFee` | Seller pays listing fee |
| `reupload_fee` | `OrderTypeReuploadFee` | Seller re-uploads deleted listing |
| `membership` | `OrderTypeMembership` | Membership purchase |

---

## Payment Statuses

| Status | Constant | Meaning |
|--------|----------|---------|
| `CREATED` | `PaymentStatusCreated` | Order created, not yet submitted to provider |
| `PENDING` | `PaymentStatusPending` | Submitted to Telebirr, awaiting user action |
| `PROCESSING` | `PaymentStatusProcessing` | In progress |
| `SUCCESSFUL` | `PaymentStatusSuccessful` | Confirmed paid, fulfillment triggered |
| `FAILED` | `PaymentStatusFailed` | Payment declined |
| `CANCELLED` | `PaymentStatusCancelled` | User cancelled |
| `EXPIRED` | `PaymentStatusExpired` | Order timed out |

---

## Payment Flow

```
1. POST /api/payments/checkout
   ├── GetUpgradeRequirements() — check KYC if needed
   ├── InitiateUpgradePayment() / InitiateListingFeePayment()
   ├── generateOrderID("HQ-{YYYYMMDD}-{random}")
   ├── Create PaymentOrder (status: CREATED)
   ├── resolveAdapter() — demo_mock or telebirr
   ├── adapter.CreatePaymentOrder() → Telebirr checkout URL
   ├── Update order: status=PENDING, checkout_url set
   └── Return { order_id, checkout_url }

2. User pays via Telebirr app

3a. Polling: GET /api/payments/orders/:orderId → VerifyAndActivatePayment()
3b. Webhook: POST /api/payments/webhook/telebirr → HandleWebhook()

4. fulfillVerifiedOrder()
   ├── tier_upgrade → upgrade user tier + expiry
   ├── listing_fee → mark listing fee_paid=true
   └── reupload_fee → restore listing access
```

---

## Telebirr Integration

**File:** `internal/service/telebirr_service.go`

### Configuration
| Field | Config | Dev Default |
|-------|--------|------------|
| App ID | `TELEBIRR_APP_ID` | HUNTIQ_TELEBIRR_APP |
| Short Code | `TELEBIRR_SHORT_CODE` | 100200 |
| API Endpoint | `TELEBIRR_API_ENDPOINT` | — |
| Notify URL | `TELEBIRR_NOTIFY_URL` | {APP_BASE_URL}/api/payments/webhook/telebirr |
| Return URL | `TELEBIRR_RETURN_URL` | {FRONTEND_URL}/payment/callback |

### HMAC Signature
`ComputeHMACSignature(payload)` → HMAC-SHA256 for webhook verification

### Order ID Format
`generateOutTradeNo()` → prefixed with "HQ-{date}-{random}"

---

## Fraud Controls in Payment

### Currency Tolerance
```go
// validateProviderPayment()
tolerance = SettingCurrencyTolerancePercent  // 0.1% (not 10%!)
if abs(received - expected) / expected > tolerance/100 → reject
```

### Idempotency
- `payment_provider_reference_claims` table
- Webhook: if `order.Status == SUCCESSFUL` already → skip (idempotent)
- Fulfillment: if `FulfillmentStatus == "completed"` already → skip

### Demo Mode Guard
- `demo_mock` webhooks disabled from processing
- Manual verify blocked for unconfigured providers
- Demo orders cannot trigger real tier changes ❓ (needs confirmation)

---

## Payment Tables

| Table | Purpose |
|-------|---------|
| `payment_orders` | All payment order records |
| `payment_provider_reference_claims` | Provider TX ID idempotency |
| `provider_configs` | Payment provider settings |
| `upgrade_requests` | Tier upgrade records |
| `transactions` | Completed transaction records |

---

## Payment Order Model Fields (key)

```go
OrderID           string   // "HQ-20261210-XXXXXX"
Provider          string   // "telebirr" | "demo_mock"
Environment       string   // "demo" | "production"
OrderType         string   // tier_upgrade | listing_fee | ...
TargetTier        *string  // gold | premium | ultra
Amount            float64  // ETB
Currency          string   // "ETB"
Status            string   // see statuses above
FulfillmentStatus string   // pending | completed
IsDemo            bool
OTPVerified       bool     // payment confirmed by OTP
CheckoutURL       *string  // Telebirr redirect URL
RawCallback       map      // raw provider response
```

---

## Admin Payment Endpoints

| Endpoint | Permission | Purpose |
|----------|-----------|---------|
| `GET /admin/payments/orders` | finance or transactions | List all orders |
| `GET /admin/payments/orders/:id` | finance or transactions | Order detail |
| `GET /admin/payments/providers` | finance | Provider configs |
| `GET /admin/fee-payments/pending` | — | Pending fee payments |
