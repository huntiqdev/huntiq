# DOC-05-04 | Listing Fees
**Document ID:** DOC-05-04 | **Pillar:** 05 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10  
**Source:** `backend/pkg/fees/calculator.go`, `backend/internal/service/fee_service.go`

## Fee Formula
```
TotalFeePercent = StartupFee + (BillableWeeks × WeeklyIncrement)
BillableWeeks   = max(0, ceil(durationDays / 7) − FreeWeeks)
FreeWeeks       = 1 (default, platform_settings.listing_free_weeks)
FeeAmount       = Price × (TotalFeePercent / 100)  [rounded to 2dp]
```

## Tier-Based Rates (Live Values from platform_settings)
| Tier | Startup | Weekly |
|------|---------|--------|
| Normal | 2.0% | 0.25% |
| Gold | 1.5% | 0.15% |
| Premium | 1.2% | 0.10% |
| Ultra | 0.75% | 0.05% |

## Duration Options
[2, 7, 30, 180, 365] days (from `pkg/constants/fees.go` → `ListingDurations`)

## Fee Snapshot at Listing Creation
When a product is created, fee parameters are snapshotted:
- `products.startup_fee_percent` / `weekly_increment_percent` / `total_fee_percent` / `total_fee_amount`
- Protects seller from retroactive rate changes after platform_settings is updated

## Payment Flow
1. Seller previews fee: `GET /api/seller/fee-preview`
2. Listing created → `fee_paid=false`, `fee_payment_pending=false`
3. Seller pays → records reference → `fee_payment_pending=true`
4. Admin verifies payment → `fee_paid=true`
5. Listing enters admin review queue

## Reupload Fee
Fixed ETB 50 (`platform_settings.listing_fee_etb`) for re-publishing force-deleted listings.
Order type: `OrderTypeReuploadFee` via payment_orders system.
