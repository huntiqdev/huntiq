# DOC-01-03 | Central Broker Business Model

**Document ID:** DOC-01-03 | **Pillar:** 01 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10  
**Source:** `backend/pkg/fees/calculator.go`, `backend/internal/service/fee_service.go`

## Model Overview
HUNTIQ acts as a **central broker** — it connects parties and earns revenue from the connection infrastructure, not from guaranteeing completed deals.

## Connection Types

| Connection | What It Is | What It Is Not |
|-----------|-----------|----------------|
| Listing | Public display of an opportunity | A sale |
| Order Request | Buyer contacts seller | An order or purchase |
| Order Accepted | Seller acknowledges | A binding contract |
| Order Completed | Seller declares done | A verified payment |
| Transaction Record | Declared financial event | A verified payment receipt |

## Revenue Streams

### 1. Listing Fee
Time-based, deducted from listing value:
```
TotalFeePercent = StartupFee + (BillableWeeks × WeeklyIncrement)
BillableWeeks = max(0, totalWeeks − FreeWeeks)  // 1 free week default
FeeAmount = Price × (TotalFeePercent / 100)
```

**Live rates (platform_settings):**
| Tier | Startup | Weekly |
|------|---------|--------|
| Normal | 2.0% | 0.25% |
| Gold | 1.5% | 0.15% |
| Premium | 1.2% | 0.10% |
| Ultra | 0.75% | 0.05% |

### 2. Broker Commission
2% of transaction value (deducted at transaction declaration, not verified payment).  
`platform_settings.broker_fee_rate` default = 2%.

### 3. Membership Upgrades
Sellers and buyers pay to upgrade their tier — lower fees and more listing slots.

### 4. Reupload Fee
Fixed ETB 50 to re-publish a listing after force-deletion for non-payment.

### 5. Referral Commission
2% of transaction value credited to the inviter who brought the transacting user.  
Normal-tier buyers generate zero commission (anti-abuse rule).  
Held for a configured period before withdrawal eligibility.

## What HUNTIQ Does NOT Earn From
- Goods delivery (not offered)
- Escrow holding (not offered)
- Advertising placements (not currently offered)
