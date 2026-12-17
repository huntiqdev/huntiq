# DOC-05-05-02 | Commission Calculation
**Document ID:** DOC-05-05-02 | **Pillar:** 05 | **Status:** IMPLEMENTED | **Reviewed:** 2026-12-10
**Source:** `backend/pkg/fees/calculator.go`

## Formula
```
BrokerFeeAmount = Price × (BrokerFeeRate / 100)  [rounded 2dp]
SellerPayout    = Price − BrokerFeeAmount
TotalCost (buyer) = Price + ListingFeeAmount
```

## Example: Gold tier, ETB 10,000, 30 days
```
StartupFee=1.5%, WeeklyIncrement=0.15%
BillableWeeks = ceil(30/7)−1 = 3
ListingFee = 10000 × (1.5 + 3×0.15)% = 10000 × 1.95% = 195 ETB
BrokerFee  = 10000 × 2% = 200 ETB
SellerPayout = 10000 − 200 = 9,800 ETB
BuyerTotal   = 10000 + 195 = 10,195 ETB
```
