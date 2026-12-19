# Listing Fees

**Document ID:** DOC-05-04  
**Pillar:** 05 — Financial and Payment System  
**Status:** IMPLEMENTED; LIVE RATES UNVERIFIED  
**Reviewed:** 2026-12-19

## Calculation

The listing-fee calculator uses seller tier, listing price, listing duration, and fee settings. Its formula is:

totalWeeks = ceil(durationDays / 7)  
billableWeeks = max(0, totalWeeks - freeWeeks)  
feePercent = startupPercent + billableWeeks × weeklyIncrementPercent  
feeAmount = price × feePercent / 100

Fee settings are loaded through the settings/cache path with code defaults as fallback. A listing stores the calculated percentage and amount when created, so those fields are a snapshot, not proof of a payment. Runtime setting values were not queried in this audit; the old fixed tier rates and fixed reupload fee are not asserted here.

## Payment and review

The authenticated seller listing-fee endpoint accepts a Telebirr payment method, payer phone, amount, and user-supplied reference; it records a claim for review and does not itself verify a provider transfer. Admin fee-payment routes allow the claim to be verified or rejected.

The unified payment flow also exposes checkout, order retrieval, payment-reference submission, and verification-case review. Provider callback behavior depends on configured integrations. A seller reference or listing-fee calculation is not provider settlement evidence.

## Implementation references

- Calculator and defaults: backend/internal/service/fee_service.go
- Settings-backed calculation and listing snapshot: backend/internal/service/product_service.go
- Seller reference submission: backend/internal/handler/seller_handler.go
- Admin verification and unified payment routes: backend/cmd/api/routes.go
- Listing fee order/payment persistence: backend/internal/service/payment_service.go, backend/internal/repository/payment_repo.go

Do not confuse listing fees with transaction broker fees. Reported agreement transactions currently store zero broker fee and zero seller proceeds.
