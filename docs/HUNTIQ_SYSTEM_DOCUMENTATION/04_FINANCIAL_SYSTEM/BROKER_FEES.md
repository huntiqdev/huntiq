# Broker Fees and Listing Fee System
> Complete fee architecture. Source-verified. 2026-12-10.

---

## Fee Formula

**File:** `pkg/fees/calculator.go` + `internal/service/fee_service.go`

```
TotalFeePercent = StartupFee + (BillableWeeks × WeeklyIncrement)
BillableWeeks   = max(0, totalWeeks − FreeWeeks)
FreeWeeks       = 1 (default, platform_settings configurable)
totalWeeks      = ceil(durationDays / 7)
FeeAmount       = Price × (TotalFeePercent / 100), rounded to 2 dp
BrokerFee       = Price × (BrokerFeeRate / 100)
SellerPayout    = Price − BrokerFee
BuyerTotal      = Price + FeeAmount
```

---

## Fee Rates by Tier (live values from platform_settings)

| Tier | Startup | Weekly Increment | Seller Price |
|------|---------|-----------------|-------------|
| Normal | 2.0% | 0.25% | Free |
| Gold | 1.5% | 0.15% | 500 ETB |
| Premium | 1.2% | 0.10% | 2,000 ETB |
| Ultra | 0.75% | 0.05% | 7,500 ETB |

---

## Listing Duration Options

**Source:** `pkg/constants/fees.go` → `ListingDurations`

```
[2, 7, 30, 180, 365] days
```

---

## Broker Fee Rate

| Setting | Value |
|---------|-------|
| `platform_settings.broker_fee_rate` | Not explicitly set (see constants) |
| `DefaultBrokerFeeRate` (fallback) | 2.0% |
| `platform_settings.referral_commission_rate` | 2% |

---

## FeeResult Structure

```go
TotalFeePercent   float64  // total listing fee %
TotalFeeAmount    float64  // ETB
BrokerFeePercent  float64  // broker commission %
BrokerFeeAmount   float64  // ETB
SellerPayout      float64  // what seller receives
TotalCost         float64  // buyer pays (price + fee)
```

---

## Fee Snapshot at Listing Creation

When a product is created:
- `startup_fee_percent` → stored in `products.startup_fee_percent`
- `weekly_increment_percent` → stored in `products.weekly_increment_percent`
- `total_fee_percent` → stored in `products.total_fee_percent`
- `total_fee_amount` → stored in `products.total_fee_amount`
- `fee_paid` → `false` (must pay before listing goes live)
- `seller_tier_snapshot` → tier at creation time

This ensures fee charged matches what was shown to seller at time of listing, even if admin changes rates later.

---

## Fee Preview API

```
GET /api/fee-options          → returns fee options for all durations
POST /api/seller/fee-preview  → preview for specific price + duration
```

Frontend component shows the fee breakdown before submission.

---

## Default Constants vs. Live Settings

**Important:** `pkg/constants/fees.go` defaults and live `platform_settings` values diverge:

| Setting | Code Default | Live Value |
|---------|-------------|------------|
| `normal_startup_fee` | 1.0% | **2.0%** |
| `gold_startup_fee` | 0.5% | **1.5%** |
| `gold_threshold` (seller price) | 5,900 ETB | **500 ETB** |
| `buyer_gold_cost` | 5,900 ETB | **200 ETB** |

The live `platform_settings` values always override the code defaults at runtime. The code defaults are only used when the DB setting is missing.

---

## Ultra Tier Fees (special calculation)

If `ultra` rate not explicitly set, service derives from premium:
- `ultra_startup = max(0.1, round(premium_startup × 0.625, 2))`
- `ultra_weekly  = max(0.05, round(premium_weekly × 0.5, 2))`

Live values in platform_settings: `ultra_startup_fee = 0.75`, `ultra_weekly_increment = 0.05`

---

## Reupload Fee

When a seller's listing is deleted (after payment non-compliance):
- `users.deleted_listings_count` incremented
- `users.reupload_payment_required = true`
- `users.paid_upload_credits = 0`
- Re-publishing requires `OrderTypeReuploadFee` payment
- `platform_settings.listing_fee_etb = 50 ETB` (fixed reupload fee)

---

## Referral Commission on Fee Payments

When a buyer with an inviter completes a tier upgrade payment:
- `ReferralService.MaybeRecordCommission()` called
- **Normal tier buyers generate zero commission** (anti-abuse rule)
- Gold/Premium buyers generate commission at `referral_commission_rate = 2%`
- Commission recorded as `pending` during holding days before withdrawal
